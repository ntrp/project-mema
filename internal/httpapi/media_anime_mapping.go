package httpapi

import (
	"fmt"
	"strings"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"media-manager/internal/animereview"
	"media-manager/internal/storage"
)

func mediaProviderMappingResponses(values []storage.MediaProviderMapping) []MediaProviderMapping {
	items := make([]MediaProviderMapping, 0, len(values))
	for _, value := range values {
		items = append(items, MediaProviderMapping{
			Id:                 openapi_types.UUID(value.ID),
			SeasonId:           optionalOpenAPIUUID(value.SeasonID),
			EpisodeId:          optionalOpenAPIUUID(value.EpisodeID),
			EntityType:         MediaProviderMappingEntityType(value.EntityType),
			ProviderName:       MetadataProviderType(value.ProviderName),
			ProviderEntityType: value.ProviderEntityType,
			ExternalId:         value.ExternalID,
			Canonical:          value.Canonical,
			Confidence:         value.Confidence,
		})
	}
	return items
}

func mediaAliasResponses(values []storage.MediaItemAlias) []MediaItemAlias {
	items := make([]MediaItemAlias, 0, len(values))
	for _, value := range values {
		// Expose the field label, never the full provider payload.
		source, _ := value.Source["field"].(string)
		if source == "" {
			source, _ = value.Source["source"].(string)
		}
		items = append(items, MediaItemAlias{
			Id:                openapi_types.UUID(value.ID),
			Alias:             value.Alias,
			NormalizedAlias:   value.NormalizedAlias,
			Language:          value.Language,
			Kind:              MediaItemAliasKind(value.Kind),
			ProviderName:      optionalMetadataProviderType(value.ProviderName),
			ProviderMappingId: optionalOpenAPIUUID(value.ProviderMappingID),
			Source:            optionalString(source),
			Local:             value.Local,
			Enabled:           !value.Disabled,
		})
	}
	return items
}

func mediaEpisodeNumberingResponses(values []storage.MediaEpisodeNumbering) []MediaEpisodeNumbering {
	items := make([]MediaEpisodeNumbering, 0, len(values))
	for _, value := range values {
		items = append(items, MediaEpisodeNumbering{
			Id:              openapi_types.UUID(value.ID),
			SeasonId:        optionalOpenAPIUUID(value.SeasonID),
			EpisodeId:       openapi_types.UUID(value.EpisodeID),
			ProviderName:    MetadataProviderType(value.ProviderName),
			NumberingScheme: MediaEpisodeNumberingNumberingScheme(value.NumberingScheme),
			SeasonNumber:    value.SeasonNumber,
			EpisodeNumber:   value.EpisodeNumber,
			AbsoluteNumber:  value.AbsoluteNumber,
		})
	}
	return items
}

func optionalMetadataProviderType(value *string) *MetadataProviderType {
	if value == nil {
		return nil
	}
	provider := MetadataProviderType(*value)
	return &provider
}

func animeProviderReview(item storage.MediaItem) AnimeProviderReview {
	review := AnimeProviderReview{
		Fields: []AnimeProviderField{}, Episodes: []AnimeProviderField{}, Aliases: mediaAliasResponses(item.Aliases),
		NumberingStrategy: optionalOpenAPINumberingStrategy(item.NumberingStrategy),
	}
	var year string
	if item.Year != nil {
		year = fmt.Sprint(*item.Year)
	}
	fields := []struct{ key, label, current string }{
		{"canonical", "Primary provider", valueOrEmpty(item.ExternalID)},
		{"title", "Title", item.Title}, {"year", "Year", year},
		{"releaseDate", "Release date", valueOrEmpty(item.ReleaseDate)},
		{"firstAirDate", "First air date", valueOrEmpty(item.FirstAirDate)},
		{"posterPath", "Poster", valueOrEmpty(item.PosterPath)},
		{"backdropPath", "Backdrop", valueOrEmpty(item.BackdropPath)},
	}
	snapshots := make(map[ResourceId]map[string]string)
	for _, m := range item.ProviderMappings {
		if m.EntityType == "media_item" {
			snapshots[m.ID] = animereview.Values(m.Facts, m.Source)
			snapshots[m.ID]["canonical"] = strings.TrimSpace(m.ExternalID)
		}
	}
	for _, field := range fields {
		row := AnimeProviderField{Field: field.key, Label: field.label, EffectiveValue: optionalString(field.current)}
		chosen, explicit := item.ProviderSelections[field.key]
		if explicit {
			row.SelectedMappingId = &chosen
		}
		current := -1
		for _, m := range item.ProviderMappings {
			value := snapshots[m.ID][field.key]
			if providerFieldKey(field.key, value) == "" {
				continue
			}
			selectable := storage.ValidAnimeMapping(item.Type, m)
			selected := selectable && providerFieldKey(field.key, value) == providerFieldKey(field.key, field.current)
			if field.key == "canonical" {
				selected = m.Canonical
				if selected {
					row.EffectiveValue = optionalString(m.ProviderName + " #" + m.ExternalID)
				}
			}
			if explicit {
				selected = m.ID == chosen
			}
			// A normalized tie does not mean two providers were chosen. Prefer
			// the exact displayed value, then the primary mapping (listed first).
			if selected && current >= 0 {
				if value == field.current && row.Values[current].Value != field.current {
					row.Values[current].Selected = false
				} else {
					selected = false
				}
			}
			if selected {
				current = len(row.Values)
			}
			row.Values = append(row.Values, AnimeProviderValue{
				MappingId: &m.ID, ProviderName: MetadataProviderType(m.ProviderName), ExternalId: m.ExternalID,
				Value: value, Selected: selected, Selectable: selectable,
			})
		}
		if len(row.Values) > 0 {
			detectProviderConflict(&row)
			review.Fields = append(review.Fields, row)
		}
	}
	review.Fields = append(review.Fields, animeAliasFields(item)...)
	review.Episodes = animeEpisodeFields(item)
	return review
}

func providerFieldKey(field, value string) string {
	switch field {
	case "aliases", "title":
		return storage.NormalizedAlias(value)
	case "posterPath", "backdropPath":
		return animereview.ArtworkKey(value)
	}
	return strings.TrimSpace(value)
}

func detectProviderConflict(field *AnimeProviderField) {
	evidence := animereview.Evidence{}
	for _, v := range field.Values {
		if field.Field == "aliases" && !v.Selected {
			continue
		}
		evidence.Add(string(v.ProviderName), providerFieldKey(field.Field, v.Value))
	}
	field.Conflict = evidence.Conflict(field.Field)
}

// Resolve a source ID only from an explicit link or an unambiguous mapping.
func reviewExternalID(item storage.MediaItem, provider string, mappingID, episodeID *ResourceId, source map[string]any) string {
	for _, key := range []string{"externalId", "providerId"} {
		if id, ok := source[key].(string); ok && id != "" {
			return id
		}
	}
	var id string
	ambiguous := false
	for _, m := range item.ProviderMappings {
		if m.ProviderName != provider {
			continue
		}
		if mappingID != nil && *mappingID == m.ID {
			return m.ExternalID
		}
		if episodeID != nil && m.EpisodeID != nil && *episodeID == *m.EpisodeID {
			return m.ExternalID
		}
		if m.EntityType == "media_item" {
			if id != "" && id != m.ExternalID {
				ambiguous = true
			}
			id = m.ExternalID
		}
	}
	if ambiguous {
		return ""
	}
	return id
}

func animeAliasFields(item storage.MediaItem) []AnimeProviderField {
	var rows []AnimeProviderField
	index := map[string]int{}
	for _, a := range item.Aliases {
		if a.Local || a.ProviderName == nil || strings.TrimSpace(a.Alias) == "" {
			continue
		}
		label := strings.ReplaceAll(a.Kind, "_", " ")
		if language := strings.TrimSpace(valueOrEmpty(a.Language)); language != "" {
			label += " · " + language
		}
		key := strings.ToLower(label)
		i, ok := index[key]
		if !ok {
			i = len(rows)
			index[key] = i
			rows = append(rows, AnimeProviderField{Field: "aliases", Label: "Aliases · " + label})
		}
		rows[i].Values = append(rows[i].Values, AnimeProviderValue{
			Value: a.Alias, ProviderName: MetadataProviderType(*a.ProviderName), MappingId: a.ProviderMappingID,
			ExternalId: reviewExternalID(item, *a.ProviderName, a.ProviderMappingID, nil, a.Source), Selected: !a.Disabled,
		})
	}
	for i := range rows {
		detectProviderConflict(&rows[i])
	}
	return rows
}

func animeEpisodeFields(item storage.MediaItem) []AnimeProviderField {
	rows := []AnimeProviderField{}
	numbers := item.Numbering()
	byEpisode := map[ResourceId][]storage.MediaEpisodeNumbering{}
	for _, n := range item.EpisodeNumbering {
		byEpisode[n.EpisodeID] = append(byEpisode[n.EpisodeID], n)
	}
	for _, season := range item.Seasons {
		for _, episode := range season.Episodes {
			if episode.ID == nil {
				continue
			}
			current := numbers.Resolve(season.ID, episode.ID, &season.SeasonNumber, &episode.EpisodeNumber)
			if len(byEpisode[*episode.ID]) == 0 && current.Source != "local" {
				continue
			}
			label := fmt.Sprintf("S%02dE%02d", season.SeasonNumber, episode.EpisodeNumber)
			if episode.Name != "" {
				label += " · " + episode.Name
			}
			row := AnimeProviderField{Field: "numbering", Label: label, EpisodeId: episode.ID, Values: []AnimeProviderValue{}}
			if current.Source == "local" {
				display := formatEpisodeNumber(current.SeasonNumber, current.EpisodeNumber, current.AbsoluteNumber)
				row.EffectiveValue = optionalString("Local override · " + display)
			}
			for _, n := range byEpisode[*episode.ID] {
				value := formatEpisodeNumber(n.SeasonNumber, n.EpisodeNumber, n.AbsoluteNumber)
				if value == "" {
					continue
				}
				selected := valueOrEmpty(item.NumberingStrategy) == n.ProviderName+"_"+n.NumberingScheme
				if item.ManualNumbering() {
					selected = current.Source == "provider" && current.ProviderName == n.ProviderName &&
						value == formatEpisodeNumber(current.SeasonNumber, current.EpisodeNumber, current.AbsoluteNumber)
				}
				if selected {
					row.EffectiveValue = optionalString(value)
				}
				row.Values = append(row.Values, AnimeProviderValue{ProviderName: MetadataProviderType(n.ProviderName), Value: value,
					ExternalId: reviewExternalID(item, n.ProviderName, nil, episode.ID, n.Source), Selected: selected})
			}
			detectProviderConflict(&row)
			rows = append(rows, row)
		}
	}
	return rows
}

func formatEpisodeNumber(season, episode, absolute *int32) string {
	if absolute != nil {
		return fmt.Sprintf("Absolute %d", *absolute)
	}
	if season != nil && episode != nil {
		return fmt.Sprintf("S%02dE%02d", *season, *episode)
	}
	return ""
}
