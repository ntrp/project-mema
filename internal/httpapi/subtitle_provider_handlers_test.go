package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"media-manager/internal/storage"
)

func TestSubtitleProviderResponseRedactsSecrets(t *testing.T) {
	response := newProviderServer(nil, "production").subtitleProviderResponse(storage.SubtitleProvider{
		Name:            "OpenSubtitles",
		Type:            "opensubtitles",
		BaseURL:         "https://api.opensubtitles.com",
		Username:        stringPtr("user"),
		Password:        stringPtr("secret"),
		APIKey:          stringPtr("key"),
		SecretFieldsSet: []string{"apiKey", "password"},
	})
	if !response.ApiKeySet || !response.PasswordSet {
		t.Fatalf("expected secret presence flags, got %#v", response)
	}
	if response.CatalogKey != "opensubtitlescom" {
		t.Fatalf("expected legacy alias catalog key, got %q", response.CatalogKey)
	}
	if len(response.SecretFieldsSet) != 2 {
		t.Fatalf("expected secret field names, got %#v", response.SecretFieldsSet)
	}
}

func TestSubtitleProviderInputValidation(t *testing.T) {
	baseURL := "https://api.opensubtitles.com"
	w := httptest.NewRecorder()
	_, ok := newProviderServer(nil, "production").subtitleProviderInput(w, SubtitleProviderRequest{
		Name:     "OpenSubtitles",
		Type:     Opensubtitles,
		BaseUrl:  &baseURL,
		Enabled:  true,
		Priority: 1001,
	})
	if ok || w.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid priority, ok=%v code=%d", ok, w.Code)
	}
}

func TestSubtitleProviderInputAllowsEnabledBSPlayerRuntimeProvider(t *testing.T) {
	w := httptest.NewRecorder()
	input, ok := newProviderServer(nil, "production").subtitleProviderInput(w, SubtitleProviderRequest{
		Name:     "BSPlayer",
		Type:     Bsplayer,
		Enabled:  true,
		Priority: 10,
	})
	if !ok || !input.Enabled || w.Code != http.StatusOK {
		t.Fatalf("expected enabled BSPlayer runtime provider to be accepted, input=%#v ok=%v code=%d", input, ok, w.Code)
	}
}

func TestSubtitleProviderInputAllowsDisabledBSPlayerRuntimeProvider(t *testing.T) {
	w := httptest.NewRecorder()
	input, ok := newProviderServer(nil, "production").subtitleProviderInput(w, SubtitleProviderRequest{
		Name:     "BSPlayer",
		Type:     Bsplayer,
		Enabled:  false,
		Priority: 10,
	})
	if !ok || input.Enabled || w.Code != http.StatusOK {
		t.Fatalf("expected disabled BSPlayer runtime provider to be accepted, input=%#v ok=%v code=%d", input, ok, w.Code)
	}
}

func TestSubtitleProviderConfigIncludesDynamicSettingsAndSecrets(t *testing.T) {
	text := "enabled"
	secret := "cookie=value"
	providerConfig := subtitleProviderConfig(storage.SubtitleProvider{
		Name:           "Dynamic Provider",
		Type:           "mock",
		Settings:       storage.SubtitleProviderSettings{"mode": {StringValue: &text}},
		SecretSettings: storage.SubtitleProviderSecretSettings{"cookies": secret},
	})
	if providerConfig.Settings["mode"].StringValue == nil || *providerConfig.Settings["mode"].StringValue != "enabled" {
		t.Fatalf("settings = %#v", providerConfig.Settings)
	}
	if providerConfig.SecretSettings["cookies"] != secret {
		t.Fatalf("secrets = %#v", providerConfig.SecretSettings)
	}
}

func TestDraftSubtitleProviderConfigIncludesDynamicSettingsAndSecrets(t *testing.T) {
	text := "fallback"
	secret := "token"
	input := storage.SubtitleProviderInput{
		Name:           "Draft",
		Type:           "mock",
		Settings:       storage.SubtitleProviderSettings{"mode": {StringValue: &text}},
		SecretSettings: storage.SubtitleProviderSecretSettings{"apiToken": secret},
	}
	providerConfig := subtitleProviderConfigFromInput(input)
	if providerConfig.Settings["mode"].StringValue == nil || *providerConfig.Settings["mode"].StringValue != "fallback" {
		t.Fatalf("settings = %#v", providerConfig.Settings)
	}
	if providerConfig.SecretSettings["apiToken"] != secret {
		t.Fatalf("secrets = %#v", providerConfig.SecretSettings)
	}
}

func TestSubtitleProviderUpdatePreservesAndClearsSecrets(t *testing.T) {
	input := storage.SubtitleProviderInput{SecretSettings: storage.SubtitleProviderSecretSettings{}}
	current := storage.SubtitleProvider{
		APIKey:         stringPtr("key"),
		Password:       stringPtr("secret"),
		SecretSettings: storage.SubtitleProviderSecretSettings{"apiKey": "key", "password": "secret"},
	}
	request := SubtitleProviderRequest{}
	input = preserveSubtitleProviderSecrets(input, request, current)

	if input.APIKey == nil || *input.APIKey != "key" {
		t.Fatalf("expected api key to be preserved")
	}
	if input.Password == nil || *input.Password != "secret" {
		t.Fatalf("expected password to be preserved")
	}

	clear := []string{"apiKey"}
	input.ClearSecretFields = clear
	input = preserveSubtitleProviderSecrets(input, SubtitleProviderRequest{ClearSecretFields: &clear}, current)
	if input.APIKey != nil || input.SecretSettings["apiKey"] != "" {
		t.Fatalf("expected api key to be cleared, got %#v", input)
	}
}

func newProviderServer(store *storage.SettingsStore, env string) *Server {
	cfg := testConfig()
	cfg.AppEnv = env
	return NewServer(cfg, store, nil, nil, nil, nil, nil)
}

func providerClient(t *testing.T, store *storage.SettingsStore, env string) acceptanceClient {
	t.Helper()
	router := chi.NewRouter()
	HandlerFromMux(newProviderServer(store, env), router)
	login := httptest.NewRecorder()
	router.ServeHTTP(login, loginRequest("admin", "admin"))
	if login.Code != http.StatusOK || len(login.Result().Cookies()) == 0 {
		t.Fatal("test admin could not sign in")
	}
	return acceptanceClient{router: router, cookie: login.Result().Cookies()[0]}
}

func TestSubtitleProviderVisibilityAndRuntimeGuards(t *testing.T) {
	store := testSettingsStore(t)
	private := "fixture-private"
	const providers = "/settings/subtitle-providers"
	legacy, err := store.CreateSubtitleProvider(t.Context(), storage.SubtitleProviderInput{
		Name: "Legacy Whisper", Type: "whisperai", Enabled: true, Password: &private,
		BaseURL: "https://example.test/?token=" + private, Settings: storage.SubtitleProviderSettings{"apiKey": {StringValue: &private}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, env := range []string{"production", "development"} {
		t.Run(env, func(t *testing.T) {
			development := env == "development"
			client := providerClient(t, store, env)
			var catalog SubtitleProviderCatalogResponse
			client.doJSON(t, "GET", "/settings/subtitle-provider-catalog", nil, 200, &catalog)
			seen := map[string]SubtitleProviderRuntimeStatus{}
			for _, entry := range catalog.Providers {
				if !entry.RuntimeStatus.Valid() || entry.RuntimeMessage == "" || !SubtitleProviderType(entry.Key).Valid() || (!development && entry.RuntimeStatus != Supported) {
					t.Fatalf("unexpected provider: %s (%s)", entry.Key, entry.RuntimeStatus)
				}
				seen[entry.Key] = entry.RuntimeStatus
			}
			if seen["opensubtitlescom"] != Supported || (seen["mock"] == Supported) != development || (seen["whisperai"] == CatalogOnly) != development || (seen["subs4free"] == CatalogOnly) != development {
				t.Errorf("wrong catalog for %s: %v", env, seen)
			}
			var listed SubtitleProviderListResponse
			client.doJSON(t, "GET", providers, nil, 200, &listed)
			if !development && len(listed.Providers) > 0 {
				t.Fatal("unavailable persisted provider listed")
			}
			if development {
				if len(listed.Providers) != 1 {
					t.Fatalf("expected a single diagnostic row, got %d", len(listed.Providers))
				}
				row := listed.Providers[0]
				if row.Enabled || row.RuntimeStatus != CatalogOnly || row.BaseUrl != "" || len(row.Settings) > 0 {
					t.Fatal("legacy row is active or contains settings")
				}
			}
			var result IntegrationTestResponse
			idPath := providers + "/" + legacy.ID.String()
			client.doJSON(t, "POST", idPath+"/test", nil, 200, &result)
			if result.Success || strings.Contains(result.Message, private) || !strings.Contains(result.Message, "Whisper") {
				t.Errorf("unexpected legacy test: %v", result)
			}
			for _, key := range []SubtitleProviderType{Whisperai, Mock} {
				if development && key == Mock {
					continue
				}
				for _, enabled := range []bool{false, true} {
					body := SubtitleProviderRequest{Name: "Unavailable", Type: key, Enabled: enabled, ApiKey: &private}
					var problem ErrorResponse
					client.doJSON(t, "POST", providers, body, 400, &problem)
					if problem.Code != "unsupported_subtitle_provider" || strings.Contains(problem.Message, private) {
						t.Errorf("invalid error: %v", problem)
					}
					client.doJSON(t, "POST", providers+"/test", body, 400, nil)
					client.doJSON(t, "PUT", idPath, body, 400, nil)
				}
			}
			client.doJSON(t, "PUT", idPath, SubtitleProviderRequest{Name: "Retyped", Type: Opensubtitlescom}, 400, nil)
		})
	}
}

func TestSubtitleProviderDevelopmentFixtureLifecycle(t *testing.T) {
	store := testSettingsStore(t)
	client := providerClient(t, store, "development")
	const providers = "/settings/subtitle-providers"
	rows := []MockSubtitleProviderRowRequest{{Title: "Film", LanguageId: "english", Format: "srt"}}
	body := SubtitleProviderRequest{Name: "Local fixture", Type: Mock, Enabled: true, MockSubtitles: &rows}
	var test IntegrationTestResponse
	client.doJSON(t, "POST", providers+"/test", body, 200, &test)
	if !test.Success {
		t.Fatal(test.Message)
	}
	var provider SubtitleProvider
	client.doJSON(t, "POST", providers, body, 201, &provider)
	if !provider.Enabled || provider.RuntimeStatus != Supported || len(provider.MockSubtitles) != 1 || provider.MockSubtitles[0].Format != "subrip" {
		t.Fatalf("created: %+v", provider)
	}
	path := providers + "/" + provider.Id.String()
	client.doJSON(t, "POST", path+"/test", nil, 200, &test)
	if !test.Success {
		t.Fatal(test.Message)
	}
	body.Enabled = false
	client.doJSON(t, "PUT", path, body, 200, &provider)
	if provider.Enabled {
		t.Fatal("updated mock should be disabled")
	}
	var listed SubtitleProviderListResponse
	production := providerClient(t, store, "production")
	production.doJSON(t, "GET", providers, nil, 200, &listed)
	if len(listed.Providers) > 0 {
		t.Fatal("production returned a disabled mock provider")
	}
	production.doJSON(t, "POST", path+"/test", nil, 200, &test)
	if test.Success {
		t.Fatal("production tested a saved development fixture")
	}
	client.doJSON(t, "DELETE", path, nil, 204, nil)
	client.doJSON(t, "POST", path+"/test", nil, 404, nil)
}
