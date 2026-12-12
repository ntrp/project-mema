package httpapi

import (
	"context"
	"net/http"

	"media-manager/internal/storage"
)

func validLibraryMatchNumbers(w http.ResponseWriter, request LibraryScanItemMatchRequest) bool {
	// A linked anime series can use an absolute release number. The store
	// resolves it against the current strategy inside the import transaction.
	if request.MediaKind == LibraryMediaKindAnimeSeries && request.MediaItemId != nil &&
		request.SeasonNumber == nil && request.EpisodeNumber != nil && *request.EpisodeNumber > 0 && *request.EpisodeNumber <= 99999 {
		return true
	}
	return validLibraryEpisodeNumbers(w, request.SeasonNumber, request.EpisodeNumber)
}

func validLibraryEpisodeNumbers(w http.ResponseWriter, season *int32, episode *int32) bool {
	if (season == nil) != (episode == nil) {
		writeError(w, http.StatusBadRequest, "invalid_episode", "Season and episode numbers must be provided together")
		return false
	}
	if season != nil && (*season < 0 || *episode < 0) {
		writeError(w, http.StatusBadRequest, "invalid_episode", "Season and episode numbers cannot be negative")
		return false
	}
	return true
}

func (s *Server) enrichLibraryImportMatch(ctx context.Context, input storage.LibraryMatchInput) (storage.LibraryMatchInput, error) {
	if input.MediaItemID != nil {
		return input, nil
	}
	mediaType, ok := scanInputMediaType(input.MediaKind)
	if !ok {
		return input, nil
	}
	enriched, err := s.enrichMediaItemInput(ctx, storage.MediaItemInput{
		Type:                mediaType,
		Title:               input.Title,
		Year:                input.Year,
		Monitored:           input.Monitored,
		ExternalProvider:    input.ExternalProvider,
		ExternalID:          input.ExternalID,
		Overview:            input.Overview,
		PosterPath:          input.PosterPath,
		MonitorMode:         input.MonitorMode,
		SeriesType:          input.SeriesType,
		MinimumAvailability: input.MinimumAvailability,
		QualityProfileID:    &input.QualityProfileID,
	})
	if err != nil {
		return storage.LibraryMatchInput{}, err
	}
	input.Title = enriched.Title
	input.Year = enriched.Year
	input.ExternalProvider = enriched.ExternalProvider
	input.ExternalID = enriched.ExternalID
	input.Overview = enriched.Overview
	input.PosterPath = enriched.PosterPath
	input.MediaMetadataSnapshot = enriched.MediaMetadataSnapshot
	return input, nil
}
