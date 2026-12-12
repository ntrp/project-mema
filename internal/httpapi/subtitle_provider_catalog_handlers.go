package httpapi

import (
	"net/http"

	"media-manager/internal/subtitles"
	"media-manager/internal/subtitles/catalog"
)

func (s *Server) ListSubtitleProviderCatalog(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	entries, err := catalog.All()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "subtitle_catalog_failed", "Could not load subtitle provider catalog")
		return
	}
	response := SubtitleProviderCatalogResponse{Providers: make([]SubtitleProviderCatalogEntry, 0, len(entries))}
	for _, entry := range entries {
		entry.RuntimeStatus, entry.RuntimeMessage = s.subtitles.ProviderStatus(entry.Key)
		if entry.RuntimeStatus == catalog.RuntimeSupported || s.cfg.IsDevelopment() {
			response.Providers = append(response.Providers, subtitleProviderCatalogEntry(entry))
		}
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) TestDraftSubtitleProvider(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var body SubtitleProviderRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	input, ok := s.subtitleProviderInput(w, body)
	if !ok {
		return
	}
	s.writeSubtitleProviderTest(w, r, subtitleProviderConfigFromInput(input))
}

func (s *Server) writeSubtitleProviderTest(w http.ResponseWriter, r *http.Request, config subtitles.Config) {
	result := s.subtitles.Test(r.Context(), config)
	writeJSON(w, http.StatusOK, IntegrationTestResponse{
		Success:   result.Success,
		Message:   result.Message,
		CheckedAt: s.now(),
		LatencyMs: int32(result.Latency.Milliseconds()),
		Details:   result.Details,
	})
}
