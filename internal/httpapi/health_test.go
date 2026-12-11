package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"media-manager/internal/config"
	"media-manager/internal/storage"
	"media-manager/internal/testdb"
)

func TestHealthReportsDatabaseAvailability(t *testing.T) {
	pool, err := pgxpool.New(t.Context(), testdb.Create(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	server := NewServer(config.Config{Version: "test-version"}, storage.NewSettingsStore(pool), nil, nil, nil, nil, nil)
	probe := func() *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		server.GetHealth(response, httptest.NewRequest(http.MethodGet, "/health", nil))
		return response
	}
	if ready := probe(); ready.Code != http.StatusOK || !strings.Contains(ready.Body.String(), `"version":"test-version"`) {
		t.Fatalf("expected ready: HTTP %d %s", ready.Code, ready.Body)
	}
	pool.Close()
	if unavailable := probe(); unavailable.Code != http.StatusServiceUnavailable || !strings.Contains(unavailable.Body.String(), `"code":"database_unavailable"`) {
		t.Fatalf("expected database_unavailable: HTTP %d %s", unavailable.Code, unavailable.Body)
	}
}
