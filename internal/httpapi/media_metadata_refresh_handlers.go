package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"media-manager/internal/metadata"
	"media-manager/internal/storage"
)

func (s *Server) RefreshMediaItemMetadata(w http.ResponseWriter, r *http.Request, id ResourceId) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}

	item, err := s.settings.GetMediaItem(r.Context(), uuid.UUID(id))
	if err != nil {
		writeSettingsError(w, err, "Could not find media item")
		return
	}
	if item.ExternalProvider == nil || item.ExternalID == nil || strings.TrimSpace(*item.ExternalID) == "" {
		writeError(w, http.StatusBadRequest, "metadata_refresh_unavailable", "Media item has no metadata provider link")
		return
	}

	providers, err := s.settings.ListMetadataProviders(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "metadata_provider_list_failed", "Could not list metadata providers")
		return
	}
	providerType, externalID := mediaRefreshProviderLink(item)
	provider, ok := metadataProviderByType(providers, providerType)
	if !ok && providerType != strings.TrimSpace(*item.ExternalProvider) {
		providerType, externalID = strings.TrimSpace(*item.ExternalProvider), strings.TrimSpace(*item.ExternalID)
		provider, ok = metadataProviderByType(providers, providerType)
	}
	if !ok {
		writeError(w, http.StatusNotFound, "metadata_provider_not_found", "Metadata provider is not configured")
		return
	}

	loadPrimary := s.freshMetadataProviderDetails
	if provider.Type == "anidb" {
		// AniDB forbids repeatedly requesting the same dataset; its details cache lasts 24 hours.
		loadPrimary = s.metadataProviderDetails
	}
	primary, err := loadPrimary(r.Context(), provider, metadata.DetailsRequest{
		MediaType:  item.Type,
		ExternalID: externalID,
	})
	if err != nil {
		writeMetadataDetailsError(w, err)
		return
	}

	resource := s.resourceWithMetadataFallback(
		r.Context(), providers, primary, s.freshMetadataProviderDetails, s.searchMetadataProvider,
	)
	input := refreshedMediaInput(item, resource)
	input, err = s.enrichAniDBFacts(r.Context(), item, providers, input, primary)
	if err != nil {
		writeMetadataDetailsError(w, err)
		return
	}
	updated, err := s.settings.UpdateMediaItemMetadata(r.Context(), item.ID, input)
	if err != nil {
		writeSettingsError(w, err, "Could not refresh media metadata")
		return
	}
	s.recordEvent(r.Context(), eventSeverityInfo, "media", "Media metadata refreshed", map[string]any{"mediaItemId": item.ID.String()})
	writeJSON(w, http.StatusOK, mediaItemResponse(updated))
}

func mediaRefreshProviderLink(item storage.MediaItem) (string, string) {
	if selected, ok := item.ProviderSelections["canonical"]; ok {
		for _, mapping := range item.ProviderMappings {
			if mapping.ID == selected && mapping.EntityType == "media_item" {
				return mapping.ProviderName, mapping.ExternalID
			}
		}
	}
	for _, mapping := range item.ProviderMappings {
		if mapping.EntityType == "media_item" && mapping.ProviderName == "anilist" && strings.TrimSpace(mapping.ExternalID) != "" {
			return "anilist", strings.TrimSpace(mapping.ExternalID)
		}
	}
	return strings.TrimSpace(*item.ExternalProvider), strings.TrimSpace(*item.ExternalID)
}

func providerMappingInputs(values []storage.MediaProviderMapping) []storage.MediaProviderMappingInput {
	inputs := make([]storage.MediaProviderMappingInput, 0, len(values))
	for _, value := range values {
		inputs = append(inputs, storage.MediaProviderMappingInput{
			SeasonID: value.SeasonID, EpisodeID: value.EpisodeID, EntityType: value.EntityType,
			ProviderName: value.ProviderName, ProviderEntityType: value.ProviderEntityType,
			ExternalID: value.ExternalID, Canonical: value.Canonical, Confidence: value.Confidence, Source: value.Source,
		})
	}
	return inputs
}

func mediaAliasInputs(values []storage.MediaItemAlias) []storage.MediaItemAliasInput {
	inputs := make([]storage.MediaItemAliasInput, 0, len(values))
	for _, value := range values {
		// Local changes have their own write path. Replaying a snapshot of them
		// as provider metadata could resurrect an alias deleted during refresh.
		if value.Local {
			continue
		}
		inputs = append(inputs, storage.MediaItemAliasInput{Alias: value.Alias, Language: value.Language,
			Kind: value.Kind, ProviderName: value.ProviderName, ProviderMappingID: value.ProviderMappingID, Source: value.Source})
	}
	return inputs
}

func refreshedMediaInput(item storage.MediaItem, resource metadata.MediaResource) storage.MediaItemInput {
	input := storage.MediaItemInput{
		Type:                  item.Type,
		ContentKind:           item.ContentKind,
		NumberingStrategy:     item.NumberingStrategy,
		Title:                 item.Title,
		Year:                  item.Year,
		Monitored:             item.Monitored,
		ExternalProvider:      item.ExternalProvider,
		ExternalID:            item.ExternalID,
		Overview:              item.Overview,
		PosterPath:            item.PosterPath,
		MediaMetadataSnapshot: item.MediaMetadataSnapshot,
		MonitorMode:           item.MonitorMode,
		SeriesType:            item.SeriesType,
		MinimumAvailability:   item.MinimumAvailability,
		QualityProfileID:      item.QualityProfileID,
		LibraryFolderID:       item.LibraryFolderID,
		ProviderMappings:      providerMappingInputs(item.ProviderMappings),
		Aliases:               mediaAliasInputs(item.Aliases),
		Tags:                  item.Tags,
	}
	return applyMediaResource(input, resource)
}

func (s *Server) CreateMediaAlias(w http.ResponseWriter, r *http.Request, id ResourceId) {
	s.saveMediaAlias(w, r, id, nil)
}

func (s *Server) UpdateMediaAlias(w http.ResponseWriter, r *http.Request, id ResourceId, aliasID MediaAliasId) {
	s.saveMediaAlias(w, r, id, &aliasID)
}

func (s *Server) saveMediaAlias(w http.ResponseWriter, r *http.Request, id ResourceId, aliasID *MediaAliasId) {
	var body MediaAliasInput
	if !s.authorizeAnimeChange(w, r, &body) {
		return
	}
	input := storage.MediaItemAliasInput{Alias: body.Alias, Kind: string(body.Kind), Language: body.Language}
	if aliasID == nil {
		aliases, err := s.settings.CreateMediaAlias(r.Context(), id, input)
		writeMediaAliases(w, aliases, err)
		return
	}
	aliases, err := s.settings.UpdateMediaAlias(r.Context(), id, *aliasID, input)
	writeMediaAliases(w, aliases, err)
}

func (s *Server) DeleteMediaAlias(w http.ResponseWriter, r *http.Request, id ResourceId, aliasID MediaAliasId) {
	if !s.authorizeAnimeChange(w, r, nil) {
		return
	}
	aliases, err := s.settings.DeleteMediaAlias(r.Context(), id, aliasID)
	writeMediaAliases(w, aliases, err)
}

func (s *Server) SetMediaAliasEnabled(w http.ResponseWriter, r *http.Request, id ResourceId, aliasID MediaAliasId) {
	// Missing or null must not be interpreted as a request to disable an alias.
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if !s.authorizeAnimeChange(w, r, &body) {
		return
	}
	if body.Enabled == nil {
		writeError(w, http.StatusBadRequest, "invalid_alias_preference", "Choose whether to enable the alias.")
		return
	}
	aliases, err := s.settings.SetMediaAliasEnabled(r.Context(), id, aliasID, *body.Enabled)
	writeMediaAliases(w, aliases, err)
}

func (s *Server) authorizeAnimeChange(w http.ResponseWriter, r *http.Request, body any) bool {
	if _, ok := s.requireAdmin(w, r); !ok {
		return false
	}
	if http.NewCrossOriginProtection().Check(r) != nil {
		writeError(w, http.StatusForbidden, "forbidden", "Use the same application origin to manage anime metadata.")
		return false
	}
	if body == nil {
		return true
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(body) != nil || decoder.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_anime_request", "Invalid anime metadata request.")
		return false
	}
	return true
}

func writeMediaAliases(w http.ResponseWriter, aliases []storage.MediaItemAlias, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, MediaAliasesResponse{Aliases: mediaAliasResponses(aliases)})
	case errors.Is(err, storage.ErrDuplicateAlias):
		writeError(w, http.StatusConflict, "duplicate_alias", "This title already exists as a local alias.")
	case errors.Is(err, storage.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_alias", "Check the alias and its kind. Only local anime aliases can be edited or deleted.")
	case errors.Is(err, storage.ErrNotFound):
		writeError(w, http.StatusNotFound, "alias_not_found", "Media item or alias not found.")
	default:
		writeError(w, http.StatusInternalServerError, "alias_update_failed", "Could not update aliases. Try again.")
	}
}

func (s *Server) GetAnimeProviderReview(w http.ResponseWriter, r *http.Request, id ResourceId) {
	if _, ok := s.requireSession(w, r); !ok {
		return
	}
	item, err := s.settings.GetMediaItem(r.Context(), id)
	writeAnimeReview(w, item, err)
}

func (s *Server) SelectAnimeProvider(w http.ResponseWriter, r *http.Request, id ResourceId) {
	var request AnimeProviderSelection
	if !s.authorizeAnimeChange(w, r, &request) {
		return
	}
	strategy := ""
	numbering := request.Field == AnimeProviderSelectionFieldNumberingStrategy
	if !request.Field.Valid() || numbering != (request.NumberingStrategy != nil) || numbering == (request.MappingId != nil) ||
		(numbering && !request.NumberingStrategy.Valid()) {
		writeError(w, http.StatusBadRequest, "invalid_selection", "Choose an existing provider source or a supported numbering strategy.")
		return
	}
	if numbering {
		strategy = string(*request.NumberingStrategy)
	}
	item, err := s.settings.SelectAnimeProvider(r.Context(), id, string(request.Field), request.MappingId, strategy)
	writeAnimeReview(w, item, err)
}

func writeAnimeReview(w http.ResponseWriter, item storage.MediaItem, err error) {
	switch {
	case errors.Is(err, storage.ErrNotFound):
		writeError(w, http.StatusNotFound, "provider_source_not_found", "Media item or provider source not found.")
	case errors.Is(err, storage.ErrInvalidInput) || (err == nil && item.ContentKind != "anime"):
		writeError(w, http.StatusBadRequest, "invalid_provider_selection", "Choose a compatible source for this anime item.")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "provider_review_failed", "Could not load or update the provider review.")
	default:
		writeJSON(w, http.StatusOK, animeProviderReview(item))
	}
}
