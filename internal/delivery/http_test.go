package delivery

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServeFilePreservesExplicitContentType(t *testing.T) {
	target := filepath.Join(t.TempDir(), "remux.unknown")
	if err := os.WriteFile(target, []byte("012345"), 0600); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/resource", nil)
	request.Header.Set("Range", "bytes=1-3")
	result := httptest.NewRecorder()
	result.Header().Set("Content-Type", "video/mp2t")
	if err := ServeFile(result, request, target); err != nil {
		t.Fatal(err)
	}
	if result.Code != http.StatusPartialContent || result.Body.String() != "123" || result.Header().Get("Content-Type") != "video/mp2t" {
		t.Fatalf("expected a video byte range, got %d %v %q", result.Code, result.Header(), result.Body)
	}
}
