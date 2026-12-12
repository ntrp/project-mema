package metadata

import (
	"strconv"
	"strings"
)

// MergeMediaResources fills fields missing from primary without replacing provider data.
func MergeMediaResources(primary, fallback MediaResource) MediaResource {
	// A filled display field belongs to its original source. Freeze both
	// providers' independent snapshots before filling any gaps.
	primary.ProviderMappings = mergeResourceMappings(primary.SourceMappings(), fallback)
	if strings.TrimSpace(primary.Title) == "" {
		primary.Title = fallback.Title
	}
	if strings.TrimSpace(primary.Type) == "" {
		primary.Type = fallback.Type
	}
	fillPointer(&primary.Year, fallback.Year)
	fillPointer(&primary.ExternalURL, fallback.ExternalURL)
	fillPointer(&primary.Overview, fallback.Overview)
	fillPointer(&primary.PosterPath, fallback.PosterPath)
	fillPointer(&primary.CollectionID, fallback.CollectionID)
	fillPointer(&primary.CollectionName, fallback.CollectionName)
	fillPointer(&primary.BackdropPath, fallback.BackdropPath)
	fillPointer(&primary.TrailerURL, fallback.TrailerURL)
	fillPointer(&primary.Status, fallback.Status)
	fillPointer(&primary.OriginalLanguage, fallback.OriginalLanguage)
	fillPointer(&primary.ReleaseDate, fallback.ReleaseDate)
	fillPointer(&primary.FirstAirDate, fallback.FirstAirDate)
	fillPointer(&primary.RuntimeMinutes, fallback.RuntimeMinutes)
	fillPointer(&primary.SeasonCount, fallback.SeasonCount)
	fillPointer(&primary.EpisodeCount, fallback.EpisodeCount)
	fillPointer(&primary.VoteAverage, fallback.VoteAverage)
	primary.Aliases = append([]Alias(nil), primary.Aliases...)
	for _, alias := range fallback.Aliases {
		if alias.ProviderName == "" {
			alias.ProviderName = fallback.ExternalProvider
		}
		if alias.Source == nil && alias.ProviderName == fallback.ExternalProvider {
			alias.Source = map[string]any{"source": "metadata_fallback", "externalId": fallback.ExternalID}
		}
		primary.Aliases = append(primary.Aliases, alias)
	}
	fillSlice(&primary.Genres, fallback.Genres)
	fillSlice(&primary.Keywords, fallback.Keywords)
	fillSlice(&primary.Facts, fallback.Facts)
	fillSlice(&primary.EpisodeFacts, fallback.EpisodeFacts)
	fillSlice(&primary.Seasons, fallback.Seasons)
	fillSlice(&primary.Cast, fallback.Cast)
	fillSlice(&primary.Crew, fallback.Crew)
	fillSlice(&primary.Recommendations, fallback.Recommendations)
	fillSlice(&primary.Similar, fallback.Similar)
	return primary
}

func fillPointer[T any](target **T, fallback *T) {
	if *target == nil {
		*target = fallback
	}
}

func fillSlice[T any](target *[]T, fallback []T) {
	if len(*target) == 0 {
		*target = fallback
	}
}

// SourceMappings attaches identity fields only to the provider that supplied
// the details. External links can point to providers we have never queried.
func (r MediaResource) SourceMappings() []ProviderMapping {
	return r.sourceMappings("primary_metadata")
}

func (r MediaResource) sourceMappings(origin string) []ProviderMapping {
	mappings := append([]ProviderMapping(nil), r.ProviderMappings...)
	if strings.TrimSpace(r.ExternalProvider) == "" || strings.TrimSpace(r.ExternalID) == "" {
		return mappings
	}
	owner := ProviderMapping{
		ProviderName: r.ExternalProvider, ProviderEntityType: r.Type, ExternalID: r.ExternalID,
		Canonical: true, Source: map[string]any{"source": origin},
	}
	if r.ExternalURL != nil && strings.TrimSpace(*r.ExternalURL) != "" {
		owner.Source["externalUrl"] = strings.TrimSpace(*r.ExternalURL)
	}
	if existing := matchingMapping(mappings, owner); existing != nil {
		existing.Canonical = true
		if existing.Facts == nil {
			existing.Facts = r.identityFacts()
		}
		return mappings
	}
	owner.Facts = r.identityFacts()
	return append(mappings, owner)
}

func (r MediaResource) identityFacts() map[string]string {
	fields := map[string]string{}
	for name, value := range map[string]*string{
		"title": &r.Title, "releaseDate": r.ReleaseDate, "firstAirDate": r.FirstAirDate,
		"posterPath": r.PosterPath, "backdropPath": r.BackdropPath,
	} {
		if value != nil && strings.TrimSpace(*value) != "" {
			fields[name] = strings.TrimSpace(*value)
		}
	}
	if r.Year != nil && *r.Year > 0 {
		fields["year"] = strconv.Itoa(int(*r.Year))
	}
	return fields
}

func mergeResourceMappings(current []ProviderMapping, fallback MediaResource) []ProviderMapping {
	for _, addition := range fallback.sourceMappings("metadata_fallback") {
		if existing := matchingMapping(current, addition); existing != nil {
			if existing.Facts == nil {
				existing.Facts = addition.Facts
			}
			continue
		}
		addition.Canonical = false
		current = append(current, addition)
	}
	return current
}

func matchingMapping(mappings []ProviderMapping, target ProviderMapping) *ProviderMapping {
	for i, m := range mappings {
		if m.ProviderName == target.ProviderName && m.ProviderEntityType == target.ProviderEntityType && m.ExternalID == target.ExternalID {
			return &mappings[i]
		}
	}
	return nil
}
