package storage

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"media-manager/internal/animereview"
	storagegen "media-manager/internal/storage/generated"
)

func hydrateMediaItemAnime(ctx context.Context, q storagegen.DBTX, item MediaItem) (MediaItem, error) {
	queries := storagegen.New(q)
	state, err := queries.GetMediaItemAnimeState(ctx, item.ID)
	if err != nil {
		return item, err
	}
	item.ContentKind = state.ContentKind
	item.NumberingStrategy = textPtr(state.NumberingStrategy)
	mappings, err := queries.ListMediaProviderMappings(ctx, item.ID)
	if err != nil {
		return item, err
	}
	for _, row := range mappings {
		mapping := mediaProviderMappingFromRow(row.AppMediaProviderMapping)
		item.ProviderMappings = append(item.ProviderMappings, mapping)
		for _, field := range row.SelectedFields {
			if item.ProviderSelections == nil {
				item.ProviderSelections = make(map[string]uuid.UUID)
			}
			item.ProviderSelections[field] = mapping.ID
		}
	}
	item.Aliases, err = listMediaAliases(ctx, queries, item.ID)
	if err != nil {
		return item, err
	}
	numbering, err := queries.ListMediaEpisodeNumbering(ctx, item.ID)
	if err != nil {
		return item, err
	}
	for _, row := range numbering {
		item.EpisodeNumbering = append(item.EpisodeNumbering, mediaEpisodeNumberingFromRow(row))
	}
	if item.Type == "serie" && item.ContentKind == "anime" {
		overrides, err := queries.ListEpisodeNumberOverrides(ctx, item.ID)
		if err != nil {
			return item, err
		}
		for _, row := range overrides {
			item.EpisodeNumberOverrides = append(item.EpisodeNumberOverrides, EpisodeNumberOverride{
				SeasonID: row.SeasonID, EpisodeID: row.EpisodeID, Note: textPtr(row.Note),
				SeasonNumber: int4Ptr(row.SeasonNumber), EpisodeNumber: int4Ptr(row.EpisodeNumber),
				AbsoluteNumber: int4Ptr(row.AbsoluteNumber),
			})
		}
	}
	return item, nil
}

func upsertAnimeMetadata(ctx context.Context, q storagegen.DBTX, mediaItemID uuid.UUID, input MediaItemInput) error {
	input.ProviderMappings = defaultProviderMappings(input)
	input.Aliases = defaultMediaAliases(input)
	queries := storagegen.New(q)
	for _, mapping := range input.ProviderMappings {
		if strings.TrimSpace(mapping.ProviderName) == "" || strings.TrimSpace(mapping.ExternalID) == "" {
			continue
		}
		if mapping.ProviderEntityType == "" && (mapping.EntityType == "" || mapping.EntityType == "media_item") {
			mapping.ProviderEntityType = input.Type
		}
		if _, err := queries.UpsertMediaProviderMapping(ctx, providerMappingParams(mediaItemID, mapping)); err != nil {
			return err
		}
	}
	for _, alias := range input.Aliases {
		if strings.TrimSpace(alias.Alias) == "" {
			continue
		}
		if _, err := queries.UpsertMediaItemAlias(ctx, aliasParams(mediaItemID, alias)); err != nil {
			return err
		}
	}
	for _, numbering := range input.EpisodeNumbering {
		if _, err := queries.UpsertMediaEpisodeNumbering(ctx, numberingParams(mediaItemID, numbering)); err != nil {
			return err
		}
	}
	return nil
}

func defaultProviderMappings(input MediaItemInput) []MediaProviderMappingInput {
	if len(input.ProviderMappings) > 0 || input.ExternalProvider == nil || input.ExternalID == nil {
		return input.ProviderMappings
	}
	return []MediaProviderMappingInput{{
		EntityType:         "media_item",
		ProviderName:       strings.TrimSpace(*input.ExternalProvider),
		ProviderEntityType: input.Type,
		ExternalID:         strings.TrimSpace(*input.ExternalID),
		Canonical:          true,
		Source:             map[string]any{"source": "primary_metadata"},
	}}
}

// On initial import without provider-specific snapshots, the primary record is
// the only available evidence. Don't infer facts from effective values on refresh.
func initialProviderMappings(input MediaItemInput) []MediaProviderMappingInput {
	mappings := defaultProviderMappings(input)
	if len(input.ProviderMappings) > 0 || len(mappings) == 0 {
		return mappings
	}
	fields := map[string]string{"title": input.Title}
	if input.Year != nil {
		fields["year"] = strconv.Itoa(int(*input.Year))
	}
	for field, value := range map[string]*string{
		"releaseDate": input.ReleaseDate, "firstAirDate": input.FirstAirDate,
		"posterPath": input.PosterPath, "backdropPath": input.BackdropPath,
	} {
		if value != nil {
			fields[field] = *value
		}
	}
	mappings[0].Facts = animereview.Values(fields, nil)
	return mappings
}

func ValidAnimeMapping(itemType string, mapping MediaProviderMapping) bool {
	if mapping.EntityType != "media_item" || mapping.ProviderEntityType != itemType ||
		mapping.SeasonID != nil || mapping.EpisodeID != nil || strings.TrimSpace(mapping.ExternalID) == "" {
		return false
	}
	switch mapping.ProviderName {
	case "tmdb", "tvdb", "anilist", "anidb":
		return itemType == "movie" || itemType == "serie"
	}
	return false
}

func defaultMediaAliases(input MediaItemInput) []MediaItemAliasInput {
	if len(input.Aliases) > 0 || strings.TrimSpace(input.Title) == "" {
		return input.Aliases
	}
	alias := MediaItemAliasInput{Alias: input.Title, Kind: "canonical", Source: map[string]any{"source": "primary_title"}}
	if input.ExternalProvider != nil {
		provider := strings.TrimSpace(*input.ExternalProvider)
		alias.ProviderName = &provider
	}
	return []MediaItemAliasInput{alias}
}

var ErrDuplicateAlias = errors.New("duplicate local media alias")

func listMediaAliases(ctx context.Context, queries *storagegen.Queries, itemID uuid.UUID) ([]MediaItemAlias, error) {
	rows, err := queries.ListMediaItemAliases(ctx, itemID)
	if err != nil {
		return nil, err
	}
	aliases := make([]MediaItemAlias, 0, len(rows))
	for _, row := range rows {
		aliases = append(aliases, mediaItemAliasFromRow(row))
	}
	return aliases, nil
}

func (s *SettingsStore) CreateMediaAlias(ctx context.Context, itemID uuid.UUID, input MediaItemAliasInput) ([]MediaItemAlias, error) {
	params, err := localAliasParams(itemID, uuid.New(), input)
	if err != nil {
		return nil, err
	}
	return s.changeMediaAlias(ctx, itemID, nil, true, func(q *storagegen.Queries) error {
		return q.InsertLocalMediaAlias(ctx, params)
	})
}

func (s *SettingsStore) UpdateMediaAlias(ctx context.Context, itemID, aliasID uuid.UUID, input MediaItemAliasInput) ([]MediaItemAlias, error) {
	params, err := localAliasParams(itemID, aliasID, input)
	if err != nil {
		return nil, err
	}
	return s.changeMediaAlias(ctx, itemID, &aliasID, true, func(q *storagegen.Queries) error {
		return q.UpdateLocalMediaAlias(ctx, storagegen.UpdateLocalMediaAliasParams(params))
	})
}

func (s *SettingsStore) DeleteMediaAlias(ctx context.Context, itemID, aliasID uuid.UUID) ([]MediaItemAlias, error) {
	return s.changeMediaAlias(ctx, itemID, &aliasID, true, func(q *storagegen.Queries) error {
		return q.DeleteLocalMediaAlias(ctx, storagegen.DeleteLocalMediaAliasParams{MediaItemID: itemID, ID: aliasID})
	})
}

func (s *SettingsStore) SetMediaAliasEnabled(ctx context.Context, itemID, aliasID uuid.UUID, enabled bool) ([]MediaItemAlias, error) {
	return s.changeMediaAlias(ctx, itemID, &aliasID, false, func(q *storagegen.Queries) error {
		if enabled {
			return q.EnableMediaAlias(ctx, aliasID)
		}
		return q.DisableMediaAlias(ctx, aliasID)
	})
}

// Serialize all writes to an item's alias set with metadata updates. The
// existence and ownership checks, mutation and updated list share a transaction.
func (s *SettingsStore) changeMediaAlias(ctx context.Context, itemID uuid.UUID, aliasID *uuid.UUID, localOnly bool,
	write func(*storagegen.Queries) error,
) ([]MediaItemAlias, error) {
	var aliases []MediaItemAlias
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		kind, err := q.LockMediaForAliases(ctx, itemID)
		if err != nil {
			return err
		}
		if kind != "anime" {
			return ErrInvalidInput
		}
		if aliasID != nil {
			local, err := q.LockMediaAlias(ctx, storagegen.LockMediaAliasParams{MediaItemID: itemID, ID: *aliasID})
			if err != nil {
				return err
			}
			if localOnly && !local {
				return ErrInvalidInput
			}
		}
		if err := write(q); err != nil {
			return err
		}
		aliases, err = listMediaAliases(ctx, q, itemID)
		return err
	})
	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return nil, ErrNotFound
		case errors.As(err, &pgErr) && pgErr.ConstraintName == "idx_media_item_aliases_local_identity":
			return nil, ErrDuplicateAlias
		}
		return nil, err
	}
	return aliases, nil
}

func localAliasParams(itemID, aliasID uuid.UUID, input MediaItemAliasInput) (storagegen.InsertLocalMediaAliasParams, error) {
	alias := strings.TrimSpace(input.Alias)
	language := normalizedOptionalString(input.Language)
	var empty storagegen.InsertLocalMediaAliasParams
	if input.ProviderName != nil || input.ProviderMappingID != nil || input.Source != nil ||
		!ValidMediaAliasKind(input.Kind) || !validAnimeText(alias, 512) ||
		(language != nil && !validAnimeText(*language, 64)) {
		return empty, ErrInvalidInput
	}
	normalized := NormalizedAlias(alias)
	// Compatibility normalization can expand a single character into multiple
	// runes. Bound the resulting index key as well as the raw title.
	if normalized == "" || len(normalized) > 2048 {
		return empty, ErrInvalidInput
	}
	return storagegen.InsertLocalMediaAliasParams{
		MediaItemID: itemID, ID: aliasID, Alias: alias, NormalizedAlias: normalized,
		AliasKind: input.Kind, Language: textValue(language),
	}, nil
}

func validAnimeText(value string, limit int) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= limit
}
