package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// EnforceSetup is an OpenAPI handler middleware: the matched route pattern is
// available, so only the exact wizard routes bypass the gate.
func (s *Server) EnforceSetup(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pattern := strings.TrimPrefix(chi.RouteContext(r.Context()).RoutePattern(), "/api")
		if !allowedDuringSetup(r.Method, pattern) {
			completed, err := s.settings.IsSetupCompleted(r.Context())
			if err != nil {
				writeError(w, http.StatusInternalServerError, "setup_status_failed", "Could not load setup status")
				return
			}
			if !completed {
				writeError(w, http.StatusConflict, "setup_required", "Complete initial setup before using this feature")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func allowedDuringSetup(method, pattern string) bool {
	switch method + " " + pattern {
	case "GET /health", "GET /setup", "POST /setup/bootstrap", "POST /setup/complete", "POST /setup/step", "POST /setup/reset",
		"POST /auth/login", "POST /auth/logout", "GET /auth/session",
		"POST /system/backups/preview", "POST /system/backups/restore",
		"GET /system/status", "GET /settings/profiles", "GET /settings/tags",
		"GET /settings/metadata-providers", "POST /settings/metadata-providers",
		"PUT /settings/metadata-providers/{id}", "DELETE /settings/metadata-providers/{id}", "POST /settings/metadata-providers/{id}/test",
		"GET /settings/indexer-catalog", "GET /settings/indexer-catalog/{definitionId}",
		"GET /settings/indexer-app-profiles", "GET /settings/indexer-proxies",
		"GET /settings/indexers", "POST /settings/indexers", "POST /settings/indexers/test",
		"GET /settings/indexers/{id}", "PUT /settings/indexers/{id}", "DELETE /settings/indexers/{id}", "POST /settings/indexers/{id}/test",
		"GET /settings/download-clients", "POST /settings/download-clients", "POST /settings/download-clients/test",
		"PUT /settings/download-clients/{id}", "DELETE /settings/download-clients/{id}", "POST /settings/download-clients/{id}/test",
		"GET /settings/library/folder-options", "POST /settings/library/folder-options",
		"GET /settings/library/path-mappings", "POST /settings/library/path-mappings", "DELETE /settings/library/path-mappings/{id}",
		"GET /settings/library/folders", "POST /settings/library/folders",
		"PATCH /settings/library/folders/{id}", "DELETE /settings/library/folders/{id}":
		return true
	default:
		return false
	}
}
