package httpapi

import (
	"strings"

	"media-manager/internal/metadata"
	"media-manager/internal/storage"
)

func mediaProviderMappings(details metadata.Details) []storage.MediaProviderMappingInput {
	sources := details.SourceMappings()
	mappings := make([]storage.MediaProviderMappingInput, 0, len(sources))
	for _, mapping := range sources {
		if mapping.ProviderName == "anidb" && mapping.Source["source"] == "primary_metadata" {
			mapping.Source = anidbArtifactSource(mapping)
		}
		mappings = append(mappings, storage.MediaProviderMappingInput{
			EntityType:         "media_item",
			ProviderName:       mapping.ProviderName,
			ProviderEntityType: mapping.ProviderEntityType,
			ExternalID:         mapping.ExternalID,
			Canonical:          mapping.Canonical,
			Source:             mapping.Source,
			Facts:              mapping.Facts,
		})
	}
	return mappings
}

func mediaAliases(details metadata.Details) []storage.MediaItemAliasInput {
	aliases := make([]storage.MediaItemAliasInput, 0, len(details.Aliases))
	for _, alias := range details.Aliases {
		provider := alias.ProviderName
		if strings.TrimSpace(provider) == "" {
			provider = details.ExternalProvider
		}
		source := alias.Source
		if source == nil {
			source = map[string]any{"source": provider + "_metadata"}
			if details.ExternalProvider == provider {
				source["externalId"] = details.ExternalID
			}
		}
		aliases = append(aliases, storage.MediaItemAliasInput{
			Alias: alias.Value, Language: alias.Language, Kind: alias.Kind, ProviderName: optionalString(provider), Source: source,
		})
	}
	return aliases
}

func mergeMediaProviderMappings(existing, next []storage.MediaProviderMappingInput, primaryProvider, primaryID, primaryType string) []storage.MediaProviderMappingInput {
	mappings := append([]storage.MediaProviderMappingInput(nil), existing...)
	if primaryProvider != "" && primaryID != "" && itemMapping(existing, primaryProvider, primaryID, primaryType) == nil &&
		itemMapping(next, primaryProvider, primaryID, primaryType) == nil {
		mappings = append(mappings, storage.MediaProviderMappingInput{EntityType: "media_item", ProviderName: primaryProvider,
			ProviderEntityType: primaryType, ExternalID: primaryID, Canonical: true, Source: map[string]any{"source": "primary_metadata"}})
	}
	for _, mapping := range next {
		if previous := itemMapping(mappings, mapping.ProviderName, mapping.ExternalID, mapping.ProviderEntityType); previous != nil {
			// A refresh can hydrate an existing external link. Keep its original
			// source, identity and canonical flag while updating its field snapshot.
			if mapping.Facts != nil {
				previous.Facts = mapping.Facts
			}
			continue
		}
		if primaryProvider != "" && primaryID != "" {
			mapping.Canonical = mapping.ProviderName == primaryProvider && mapping.ExternalID == primaryID && mapping.ProviderEntityType == primaryType
		}
		mappings = append(mappings, mapping)
	}
	return mappings
}

func itemMapping(mappings []storage.MediaProviderMappingInput, provider, externalID, entityType string) *storage.MediaProviderMappingInput {
	for i, m := range mappings {
		if (m.EntityType == "" || m.EntityType == "media_item") && m.ProviderName == provider && m.ExternalID == externalID &&
			(m.ProviderEntityType == entityType || m.ProviderEntityType == "") {
			return &mappings[i]
		}
	}
	return nil
}

func mergeMediaAliases(existing, next []storage.MediaItemAliasInput) []storage.MediaItemAliasInput {
	return append(append([]storage.MediaItemAliasInput(nil), existing...), next...)
}
