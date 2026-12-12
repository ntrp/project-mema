package testmocks

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"media-manager/internal/storage"
)

// SubtitleMedia creates a movie and a matching provider in the caller's isolated database.
// An empty mockFormat selects the OpenSubtitles fixture.
func SubtitleMedia(t *testing.T, store *storage.SettingsStore, mockFormat string) (storage.MediaItem, storage.SubtitleProvider) {
	t.Helper()
	ctx := t.Context()
	tmp := t.TempDir()
	folder, err := store.CreateLibraryFolder(ctx, tmp, "movie")
	if err != nil {
		t.Fatal(err)
	}
	mediaPath := filepath.Join(tmp, "Scenario.Movie.2026.mkv")
	if err := os.WriteFile(mediaPath, []byte("movie"), 0o644); err != nil {
		t.Fatal(err)
	}
	apiKey := "subtitle-key"
	input := storage.SubtitleProviderInput{
		Name: "Scenario Subtitles", Type: "opensubtitles", BaseURL: "https://api.opensubtitles.com", APIKey: &apiKey, Enabled: true,
	}
	if mockFormat != "" {
		input = storage.SubtitleProviderInput{
			Name: "Mock Subtitles", Type: "mock", BaseURL: "mock://subtitles", Enabled: true,
			MockSubtitles: []storage.MockSubtitleProviderRowInput{{Title: "Scenario Movie", LanguageID: "english", Format: mockFormat}},
		}
	}
	provider, err := store.CreateSubtitleProvider(ctx, input)
	if err != nil || provider.ID == uuid.Nil {
		t.Fatalf("provider = %#v err=%v", provider, err)
	}
	year := int32(2026)
	item, err := store.CreateMediaItem(ctx, storage.MediaItemInput{
		Type: "movie", Title: "Scenario Movie", Year: &year, Monitored: true, LibraryFolderID: &folder.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	item.FilePaths = []string{mediaPath}
	if err := store.RecordImportedMediaFile(ctx, item, mediaPath); err != nil {
		t.Fatal(err)
	}
	item.SubtitleMode = "mixed"
	item.SubtitleTargets = []storage.MediaProfileSubtitleTarget{{LanguageID: "english"}}
	return item, provider
}

func SubtitleProviderClient(t *testing.T, searchStatus int) *http.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Api-Key") != "subtitle-key" {
			t.Errorf("missing api key header")
		}
		switch r.URL.Path {
		case "/api/v1/subtitles":
			w.WriteHeader(searchStatus)
			if searchStatus == http.StatusOK {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{{
						"attributes": map[string]any{
							"language":       "en",
							"download_count": 10,
							"url":            "https://provider.test/subtitle/44",
							"files": []map[string]any{{
								"file_id":   44,
								"file_name": "Scenario.Movie.2026.srt",
							}},
						},
					}},
				})
			}
		case "/api/v1/download":
			_ = json.NewEncoder(w).Encode(map[string]any{"link": "https://dl.opensubtitles.com/file.srt"})
		case "/file.srt":
			_, _ = w.Write([]byte("1\n00:00:00,000 --> 00:00:01,000\nScenario\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return subtitleProviderClient(server)
}

type subtitleRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn subtitleRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func subtitleProviderClient(server *httptest.Server) *http.Client {
	return &http.Client{Transport: subtitleRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		clone := request.Clone(request.Context())
		clone.URL.Scheme = "http"
		clone.URL.Host = server.Listener.Addr().String()
		return server.Client().Transport.RoundTrip(clone)
	})}
}
