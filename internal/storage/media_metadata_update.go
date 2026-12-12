package storage

import (
	"context"
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"media-manager/internal/animereview"
	storagegen "media-manager/internal/storage/generated"
)

func (s *SettingsStore) UpdateMediaItemMetadata(ctx context.Context, id uuid.UUID, input MediaItemInput) (MediaItem, error) {
	input = normalizeMediaItemOptions(input)
	metadataPayloads, err := marshalMediaMetadata(input.MediaMetadataSnapshot)
	if err != nil {
		return MediaItem{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	if err := storagegen.New(tx).UpdateMediaItemMetadataRecord(ctx, mediaItemMetadataParams(id, input, metadataPayloads)); err != nil {
		return MediaItem{}, err
	}
	if err := materializeMediaSeriesSnapshot(ctx, tx, id, input); err != nil {
		return MediaItem{}, err
	}
	if err := upsertAnimeMetadata(ctx, tx, id, input); err != nil {
		return MediaItem{}, err
	}
	if input.ContentKind == "anime" {
		if err := restoreProviderSelections(ctx, storagegen.New(tx), id, input.Type); err != nil {
			return MediaItem{}, err
		}
	}
	item, err := getMediaItem(ctx, tx, id)
	if err != nil {
		return MediaItem{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MediaItem{}, err
	}
	return item, nil
}

// SelectAnimeProvider serializes choices with metadata updates on the parent
// row. Both the local reference and the effective media columns commit together.
func (s *SettingsStore) SelectAnimeProvider(ctx context.Context, itemID uuid.UUID, field string, mappingID *uuid.UUID, strategy string) (MediaItem, error) {
	var item MediaItem
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		entity, err := q.LockAnimeProviderReview(ctx, itemID)
		if err != nil {
			return err
		}
		if entity.ContentKind != "anime" {
			return ErrInvalidInput
		}
		values := storagegen.ApplyAnimeProviderSelectionsParams{ID: itemID}
		if field == "numberingStrategy" {
			valid := normalizeNumberingStrategy(entity.MediaType, entity.ContentKind, &strategy)
			if mappingID != nil || valid == nil || *valid != strategy {
				return ErrInvalidInput
			}
			values.NumberingStrategy = textValue(&strategy)
		} else {
			if mappingID == nil || strategy != "" {
				return ErrInvalidInput
			}
			row, err := q.GetReviewProviderMapping(ctx, storagegen.GetReviewProviderMappingParams{MediaItemID: itemID, ID: *mappingID})
			if err != nil {
				return err
			}
			if err := selectProviderValue(&values, entity.MediaType, field, row); err != nil {
				return err
			}
			if field == "canonical" {
				if err := replaceCanonicalProvider(ctx, q, itemID, row.ID); err != nil {
					return err
				}
			}
			if err := q.SetMediaProviderSelection(ctx, storagegen.SetMediaProviderSelectionParams{
				MediaItemID: itemID, Field: field, MappingID: row.ID,
			}); err != nil {
				return err
			}
		}
		if err := q.ApplyAnimeProviderSelections(ctx, values); err != nil {
			return err
		}
		item, err = getMediaItem(ctx, tx, itemID)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return MediaItem{}, ErrNotFound
	}
	if err != nil {
		return MediaItem{}, err
	}
	return item, nil
}

func replaceCanonicalProvider(ctx context.Context, q *storagegen.Queries, itemID, mappingID uuid.UUID) error {
	if err := q.ClearCanonicalMediaProvider(ctx, itemID); err != nil {
		return err
	}
	n, err := q.SetCanonicalMediaProvider(ctx, storagegen.SetCanonicalMediaProviderParams{MediaItemID: itemID, ID: mappingID})
	if err == nil && n != 1 {
		return ErrNotFound
	}
	return err
}

func restoreProviderSelections(ctx context.Context, q *storagegen.Queries, itemID uuid.UUID, itemType string) error {
	rows, err := q.ListMediaProviderSelections(ctx, itemID)
	if err != nil || len(rows) == 0 {
		return err
	}
	values := storagegen.ApplyAnimeProviderSelectionsParams{ID: itemID}
	for _, row := range rows {
		if err := selectProviderValue(&values, itemType, row.Field, row.AppMediaProviderMapping); err != nil {
			return err
		}
	}
	return q.ApplyAnimeProviderSelections(ctx, values)
}

func selectProviderValue(values *storagegen.ApplyAnimeProviderSelectionsParams, itemType, field string, row storagegen.AppMediaProviderMapping) error {
	mapping := mediaProviderMappingFromRow(row)
	if !ValidAnimeMapping(itemType, mapping) {
		return ErrInvalidInput
	}
	if field == "canonical" {
		values.ExternalProvider = textValue(&mapping.ProviderName)
		values.ExternalID = textValue(&mapping.ExternalID)
		return nil
	}
	value := animereview.Values(mapping.Facts, mapping.Source)[field]
	if value == "" {
		return ErrInvalidInput
	}
	switch field {
	case "title":
		values.Title = textValue(&value)
	case "year":
		year, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return ErrInvalidInput
		}
		n := int32(year)
		values.Year = int4Value(&n)
	case "releaseDate":
		values.ReleaseDate = textValue(&value)
	case "firstAirDate":
		values.FirstAirDate = textValue(&value)
	case "posterPath":
		values.PosterPath = textValue(&value)
	case "backdropPath":
		values.BackdropPath = textValue(&value)
	default:
		return ErrInvalidInput
	}
	return nil
}

func mediaItemMetadataParams(
	id uuid.UUID,
	input MediaItemInput,
	payloads mediaMetadataPayloads,
) storagegen.UpdateMediaItemMetadataRecordParams {
	return storagegen.UpdateMediaItemMetadataRecordParams{
		MediaType:         input.Type,
		ContentKind:       input.ContentKind,
		Title:             input.Title,
		Year:              int4Value(input.Year),
		ExternalProvider:  textValue(input.ExternalProvider),
		ExternalID:        textValue(input.ExternalID),
		Overview:          textValue(input.Overview),
		PosterPath:        textValue(input.PosterPath),
		CollectionID:      textValue(input.CollectionID),
		CollectionName:    textValue(input.CollectionName),
		BackdropPath:      textValue(input.BackdropPath),
		MetadataStatus:    textValue(input.MetadataStatus),
		OriginalLanguage:  textValue(input.OriginalLanguage),
		NumberingStrategy: textValue(input.NumberingStrategy),
		ReleaseDate:       textValue(input.ReleaseDate),
		FirstAirDate:      textValue(input.FirstAirDate),
		RuntimeMinutes:    int4Value(input.RuntimeMinutes),
		SeasonCount:       int4Value(input.SeasonCount),
		EpisodeCount:      int4Value(input.EpisodeCount),
		VoteAverage:       float8Value(input.VoteAverage),
		Genres:            payloads.genres,
		Keywords:          payloads.keywords,
		Facts:             payloads.facts,
		Seasons:           payloads.seasons,
		CastMembers:       payloads.cast,
		CrewMembers:       payloads.crew,
		Recommendations:   payloads.recommendations,
		SimilarMedia:      payloads.similar,
		ID:                id,
	}
}
