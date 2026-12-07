package storage

import "testing"

func TestMetadataProviderDefaultsAndSavedChoices(t *testing.T) {
	ctx, store := testDBStore(t)
	assertProviders := func(want map[string]bool) map[string]MetadataProvider {
		t.Helper()
		providers, err := store.ListMetadataProviders(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(providers) != len(want) {
			t.Fatalf("got %d metadata providers, want %d", len(providers), len(want))
		}
		byType := make(map[string]MetadataProvider, len(providers))
		for _, provider := range providers {
			if enabled, ok := want[provider.Type]; !ok || provider.Enabled != enabled {
				t.Fatalf("unexpected metadata provider %s (enabled=%t), want %v", provider.Type, provider.Enabled, want)
			}
			byType[provider.Type] = provider
		}
		return byType
	}

	seeded := assertProviders(map[string]bool{"tmdb": true, "tvdb": false})
	if err := store.DeleteMetadataProvider(ctx, seeded["tvdb"].ID); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureDefaultMetadataProviders(ctx); err != nil {
		t.Fatal(err)
	}
	defaults := assertProviders(map[string]bool{"tmdb": true, "tvdb": false, "anilist": false, "anidb": false})
	for _, providerType := range []string{"tmdb", "tvdb", "anilist"} {
		provider := defaults[providerType]
		if _, err := store.UpdateMetadataProvider(ctx, provider.ID, MetadataProviderInput{
			Name: provider.Name, Type: provider.Type, BaseURL: provider.BaseURL,
			Enabled: !provider.Enabled, Priority: provider.Priority,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := EnsureSchema(ctx, store.pool.Config().ConnString()); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureDefaultMetadataProviders(ctx); err != nil {
		t.Fatal(err)
	}
	assertProviders(map[string]bool{"tmdb": false, "tvdb": true, "anilist": true, "anidb": false})
}
