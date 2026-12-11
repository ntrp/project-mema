package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func requestSetupStep(router http.Handler, cookie *http.Cookie, id string, skip bool) *httptest.ResponseRecorder {
	return setupTestRequest(router, "POST", "/setup/step", fmt.Sprintf(`{"id":%q,"skip":%t}`, id, skip), cookie)
}

func assertSetupIDs(t *testing.T, status SetupStatus, want ...string) {
	t.Helper()
	var ids []string
	for _, step := range status.Steps {
		ids = append(ids, step.Id)
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("setup IDs = %v; want %v", ids, want)
	}
}

func assertSetupOutcome(t *testing.T, status SetupStatus, id string, ok, skipped bool) {
	t.Helper()
	for _, step := range status.Steps {
		if step.Id == id && step.Ok == ok && step.Skipped != nil && *step.Skipped == skipped {
			return
		}
	}
	t.Fatalf("expected step %q with ok=%t skipped=%t, got %+v", id, ok, skipped, status)
}
