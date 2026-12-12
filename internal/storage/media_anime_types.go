package storage

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"media-manager/internal/animereview"
	storagegen "media-manager/internal/storage/generated"
)

type MediaProviderMapping struct {
	ID                 uuid.UUID
	MediaItemID        uuid.UUID
	SeasonID           *uuid.UUID
	EpisodeID          *uuid.UUID
	EntityType         string
	ProviderName       string
	ProviderEntityType string
	ExternalID         string
	Canonical          bool
	Confidence         *float64
	Source             map[string]any
	Facts              map[string]string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type MediaProviderMappingInput struct {
	SeasonID           *uuid.UUID
	EpisodeID          *uuid.UUID
	EntityType         string
	ProviderName       string
	ProviderEntityType string
	ExternalID         string
	Canonical          bool
	Confidence         *float64
	Source             map[string]any
	Facts              map[string]string
}

type MediaItemAlias struct {
	ID                uuid.UUID
	MediaItemID       uuid.UUID
	Local             bool
	Disabled          bool
	Alias             string
	NormalizedAlias   string
	Language          *string
	Kind              string
	ProviderName      *string
	ProviderMappingID *uuid.UUID
	Source            map[string]any
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type MediaItemAliasInput struct {
	Alias             string
	Language          *string
	Kind              string
	ProviderName      *string
	ProviderMappingID *uuid.UUID
	Source            map[string]any
}

type MediaEpisodeNumbering struct {
	ID              uuid.UUID
	MediaItemID     uuid.UUID
	SeasonID        *uuid.UUID
	EpisodeID       uuid.UUID
	ProviderName    string
	NumberingScheme string
	SeasonNumber    *int32
	EpisodeNumber   *int32
	AbsoluteNumber  *int32
	Source          map[string]any
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// EpisodeNumberOverride belongs to the library. It is never provider metadata.
type EpisodeNumberOverride struct {
	SeasonID       uuid.UUID
	EpisodeID      uuid.UUID
	SeasonNumber   *int32
	EpisodeNumber  *int32
	AbsoluteNumber *int32
	Note           *string
}

type MediaEpisodeNumberingInput struct {
	SeasonID        *uuid.UUID
	EpisodeID       uuid.UUID
	ProviderName    string
	NumberingScheme string
	SeasonNumber    *int32
	EpisodeNumber   *int32
	AbsoluteNumber  *int32
	Source          map[string]any
}

func providerMappingParams(mediaItemID uuid.UUID, input MediaProviderMappingInput) storagegen.UpsertMediaProviderMappingParams {
	if input.EntityType == "" {
		input.EntityType = "media_item"
	}
	if input.ProviderEntityType == "" {
		input.ProviderEntityType = input.EntityType
	}
	return storagegen.UpsertMediaProviderMappingParams{
		ID:                 uuid.New(),
		MediaItemID:        mediaItemID,
		SeasonID:           input.SeasonID,
		EpisodeID:          input.EpisodeID,
		EntityType:         input.EntityType,
		ProviderName:       input.ProviderName,
		ProviderEntityType: input.ProviderEntityType,
		ExternalID:         input.ExternalID,
		Canonical:          input.Canonical,
		Confidence:         float8Value(input.Confidence),
		Source:             jsonObject(input.Source),
		ProviderFacts:      jsonObject(animereview.Values(input.Facts, nil)),
	}
}

func aliasParams(mediaItemID uuid.UUID, input MediaItemAliasInput) storagegen.UpsertMediaItemAliasParams {
	if input.Kind == "" {
		input.Kind = "canonical"
	}
	return storagegen.UpsertMediaItemAliasParams{
		ID:                uuid.New(),
		MediaItemID:       mediaItemID,
		Alias:             strings.TrimSpace(input.Alias),
		NormalizedAlias:   NormalizedAlias(input.Alias),
		Language:          textValue(input.Language),
		AliasKind:         input.Kind,
		ProviderName:      textValue(input.ProviderName),
		ProviderMappingID: input.ProviderMappingID,
		Source:            jsonObject(input.Source),
	}
}

func numberingParams(mediaItemID uuid.UUID, input MediaEpisodeNumberingInput) storagegen.UpsertMediaEpisodeNumberingParams {
	return storagegen.UpsertMediaEpisodeNumberingParams{
		ID:              uuid.New(),
		MediaItemID:     mediaItemID,
		SeasonID:        input.SeasonID,
		EpisodeID:       input.EpisodeID,
		ProviderName:    input.ProviderName,
		NumberingScheme: input.NumberingScheme,
		SeasonNumber:    int4Value(input.SeasonNumber),
		EpisodeNumber:   int4Value(input.EpisodeNumber),
		AbsoluteNumber:  int4Value(input.AbsoluteNumber),
		Source:          jsonObject(input.Source),
	}
}

func mediaProviderMappingFromRow(row storagegen.AppMediaProviderMapping) MediaProviderMapping {
	var facts map[string]string
	_ = json.Unmarshal(row.ProviderFacts, &facts)
	return MediaProviderMapping{
		ID:                 row.ID,
		MediaItemID:        row.MediaItemID,
		SeasonID:           row.SeasonID,
		EpisodeID:          row.EpisodeID,
		EntityType:         row.EntityType,
		ProviderName:       row.ProviderName,
		ProviderEntityType: row.ProviderEntityType,
		ExternalID:         row.ExternalID,
		Canonical:          row.Canonical,
		Confidence:         float8Ptr(row.Confidence),
		Source:             jsonMap(row.Source),
		Facts:              facts,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func mediaItemAliasFromRow(row storagegen.ListMediaItemAliasesRow) MediaItemAlias {
	return MediaItemAlias{
		ID:                row.ID,
		MediaItemID:       row.MediaItemID,
		Local:             row.IsLocal,
		Disabled:          row.Disabled,
		Alias:             row.Alias,
		NormalizedAlias:   row.NormalizedAlias,
		Language:          textPtr(row.Language),
		Kind:              row.AliasKind,
		ProviderName:      textPtr(row.ProviderName),
		ProviderMappingID: row.ProviderMappingID,
		Source:            jsonMap(row.Source),
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func mediaEpisodeNumberingFromRow(row storagegen.AppMediaEpisodeNumbering) MediaEpisodeNumbering {
	return MediaEpisodeNumbering{
		ID:              row.ID,
		MediaItemID:     row.MediaItemID,
		SeasonID:        row.SeasonID,
		EpisodeID:       row.EpisodeID,
		ProviderName:    row.ProviderName,
		NumberingScheme: row.NumberingScheme,
		SeasonNumber:    int4Ptr(row.SeasonNumber),
		EpisodeNumber:   int4Ptr(row.EpisodeNumber),
		AbsoluteNumber:  int4Ptr(row.AbsoluteNumber),
		Source:          jsonMap(row.Source),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

var aliasNormalizePattern = regexp.MustCompile(`[^\pL\pN]+`)

// NormalizedAlias compares titles across scripts, punctuation and character widths.
func NormalizedAlias(value string) string {
	return aliasNormalizePattern.ReplaceAllString(strings.ToLower(norm.NFKC.String(value)), "")
}

func ValidMediaAliasKind(kind string) bool {
	switch kind {
	case "canonical", "romaji", "english", "native", "synonym", "release_title":
		return true
	}
	return false
}

func jsonObject[T any](source map[string]T) []byte {
	if source == nil {
		source = map[string]T{}
	}
	payload, _ := json.Marshal(source)
	return payload
}

func jsonMap(payload []byte) map[string]any {
	source := map[string]any{}
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &source)
	}
	return source
}
