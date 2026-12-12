package subtitles

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"media-manager/internal/subtitles/catalog"
	"media-manager/internal/subtitles/providercore"
)

func TestCatalogMatchesInstalledAdapters(t *testing.T) {
	production, dev := NewService(nil), NewServiceForEnvironment(nil, true)
	for _, entry := range catalog.MustAll() {
		status, message := dev.ProviderStatus(entry.Key)
		if status != entry.RuntimeStatus || message == "" {
			t.Errorf("%s: catalog status %q, runtime status %q and message %q", entry.Key, entry.RuntimeStatus, status, message)
		}
		productionStatus, _ := production.ProviderStatus(entry.Key)
		if (productionStatus == catalog.RuntimeSupported) != (status == catalog.RuntimeSupported && entry.Key != "mock") || RuntimeSupported(entry.Key) != (productionStatus == catalog.RuntimeSupported) {
			t.Errorf("%s: production status %q", entry.Key, productionStatus)
		}
	}
	if !RuntimeSupported(" OpenSubtitles ") {
		t.Error("legacy alias should be supported")
	}
}

func TestUnavailableAdaptersRefuseEveryOperation(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("unavailable provider should never run")
		return nil, nil
	})}
	for _, tc := range []struct {
		key         string
		development bool
		want        error
	}{
		{"whisperai", false, ErrCatalogOnlyProvider},
		{"whisperai", true, ErrCatalogOnlyProvider},
		{"subs4free", false, ErrCatalogOnlyProvider},
		{" MOCK ", false, ErrUnsupportedProvider},
		{"unknown", true, ErrUnsupportedProvider},
	} {
		s := NewServiceForEnvironment(client, tc.development)
		cfg := Config{Type: tc.key, BaseURL: "https://example.test", SecretSettings: map[string]string{"token": "private-value"}}
		if result := s.Test(t.Context(), cfg); result.Success || !strings.Contains(result.Message, tc.want.Error()) || strings.Contains(result.Message, "private-value") {
			t.Errorf("test %s: %+v", tc.key, result)
		}
		if _, err := s.Search(t.Context(), cfg, SearchRequest{}); !errors.Is(err, tc.want) {
			t.Errorf("search %s: %v", tc.key, err)
		}
		if _, err := s.Download(t.Context(), cfg, Candidate{}); !errors.Is(err, tc.want) {
			t.Errorf("download %s: %v", tc.key, err)
		}
	}
}

func TestSupportedProvidersDetectTransportFailureWithoutExposingCredentials(t *testing.T) {
	secret := "fixture-secret"
	for _, entry := range catalog.MustAll() {
		if entry.RuntimeStatus != catalog.RuntimeSupported || entry.Key == "mock" {
			continue
		}
		t.Run(entry.Key, func(t *testing.T) {
			sent := false
			service := NewService(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				sent = true
				return nil, fmt.Errorf("offline %s", secret)
			})})
			cfg := Config{Type: entry.Key, APIKey: &secret, Password: &secret, Username: &secret, SecretSettings: map[string]string{}}
			for _, field := range entry.Fields {
				if field.Secret {
					cfg.SecretSettings[field.Key] = secret
				}
				if field.Key == "baseUrl" && len(field.Options) > 0 {
					cfg.BaseURL = field.Options[0]
				}
			}
			if entry.Key == "subsarr" {
				cfg.BaseURL = "http://localhost:9001"
			}
			result := service.Test(t.Context(), cfg)
			if !sent || result.Success || result.Message == "" || strings.Contains(result.Message, secret) {
				t.Fatalf("sent=%v result=%+v", sent, result)
			}
		})
	}
}

func TestProviderErrorMessagesAreSafeAndActionable(t *testing.T) {
	for _, tc := range []struct {
		cause error
		want  string
	}{
		{context.Canceled, "canceled"},
		{context.DeadlineExceeded, "deadline"},
		{ErrCredentialsRequired, "API key"},
		{providercore.ErrAntiCaptchaRequired, "CAPTCHA"},
		{providercore.ErrPrivateMembershipRequired, "membership"},
		{providercore.ErrReleaseProvenanceRequired, "tracker"},
		{providercore.ErrProviderPrerequisiteMissing, "fields"},
		{errors.New("http status 401"), "credentials"},
		{errors.New("HTTP 429"), "rate limit"},
		{errors.New("http status 500"), "HTTP 500"},
		{providercore.ErrProviderBrokenUpstream, "quota"},
	} {
		got := safeProviderError(fmt.Errorf("%w: server echoed fixture-secret", tc.cause)).Error()
		if !strings.Contains(got, tc.want) || strings.Contains(got, "fixture-secret") {
			t.Errorf("want %q, got %q", tc.want, got)
		}
	}
}
