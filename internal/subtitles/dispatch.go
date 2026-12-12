package subtitles

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"media-manager/internal/subtitles/catalog"
	"media-manager/internal/subtitles/providercore"
	"media-manager/internal/subtitles/providers"
	"media-manager/internal/subtitles/security"
)

var (
	ErrCredentialsRequired = errors.New("subtitle provider API key is required")
	ErrUnsupportedProvider = errors.New("unsupported subtitle provider")
	ErrCatalogOnlyProvider = errors.New("subtitle provider is catalog-only")
)

type providerAdapter interface {
	Test(context.Context, *Service, Config) error
	Search(context.Context, *Service, Config, SearchRequest) ([]Candidate, error)
	Download(context.Context, *Service, Config, Candidate) (Download, error)
}

type registeredProviderAdapter struct {
	adapter providercore.Adapter
}

func (a registeredProviderAdapter) Test(ctx context.Context, service *Service, config Config) error {
	return a.adapter.Test(ctx, service, config)
}

func (a registeredProviderAdapter) Search(ctx context.Context, service *Service, config Config, request SearchRequest) ([]Candidate, error) {
	return a.adapter.Search(ctx, service, config, request)
}

func (a registeredProviderAdapter) Download(ctx context.Context, service *Service, config Config, candidate Candidate) (Download, error) {
	return a.adapter.Download(ctx, service, config, candidate)
}

var providerRegistry = map[string]providerAdapter{
	"mock":             mockAdapter{},
	"opensubtitlescom": openSubtitlesAdapter{providerKey: "opensubtitlescom"},
}

func (s *Service) Test(ctx context.Context, config Config) TestResult {
	start := time.Now()
	err := s.testProvider(ctx, config)
	latency := time.Since(start)
	if err != nil {
		return TestResult{
			Success: false,
			Message: err.Error(),
			Latency: latency,
			Details: map[string]any{"provider": config.Type},
		}
	}
	return TestResult{
		Success: true,
		Message: "Subtitle provider connection OK",
		Latency: latency,
		Details: map[string]any{"provider": canonicalProviderKey(config.Type)},
	}
}

func (s *Service) Search(
	ctx context.Context,
	config Config,
	request SearchRequest,
) ([]Candidate, error) {
	adapter, err := s.adapterFor(config.Type)
	if err != nil {
		return nil, err
	}
	candidates, err := adapter.Search(ctx, s, config, request)
	return candidates, safeProviderError(err)
}

func (s *Service) Download(ctx context.Context, config Config, candidate Candidate) (Download, error) {
	adapter, err := s.adapterFor(config.Type)
	if err != nil {
		return Download{}, err
	}
	download, err := adapter.Download(ctx, s, config, candidate)
	return download, safeProviderError(err)
}

func (s *Service) testProvider(ctx context.Context, config Config) error {
	adapter, err := s.adapterFor(config.Type)
	if err != nil {
		return err
	}
	return safeProviderError(adapter.Test(ctx, s, config))
}

// Keep the embedded policy independent of adapter registration. A registered
// adapter can still lack the application dependencies required to run it.
var runtimeCatalog = func() map[string]catalog.Entry {
	entries := catalog.MustAll()
	index := make(map[string]catalog.Entry, len(entries))
	for _, entry := range entries {
		index[entry.Key] = entry
	}
	return index
}()

func RuntimeSupported(providerType string) bool {
	return NewService(nil).UnsupportedRuntimeError(providerType) == nil
}

func (s *Service) UnsupportedRuntimeError(providerType string) error {
	_, err := s.adapterFor(providerType)
	return err
}

func (s *Service) ProviderStatus(providerType string) (catalog.RuntimeStatus, string) {
	_, status, message := s.resolveProvider(providerType)
	return status, message
}

func (s *Service) adapterFor(providerType string) (providerAdapter, error) {
	adapter, status, message := s.resolveProvider(providerType)
	switch status {
	case catalog.RuntimeSupported:
		return adapter, nil
	case catalog.RuntimeCatalogOnly:
		return nil, fmt.Errorf("%w: %s", ErrCatalogOnlyProvider, message)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedProvider, message)
	}
}

func (s *Service) resolveProvider(providerType string) (providerAdapter, catalog.RuntimeStatus, string) {
	key := canonicalProviderKey(providerType)
	entry, ok := runtimeCatalog[key]
	if !ok {
		return nil, catalog.RuntimeUnsupported, "Choose a provider from the catalog."
	}
	if entry.RuntimeStatus != catalog.RuntimeSupported {
		return nil, entry.RuntimeStatus, entry.RuntimeMessage
	}
	if key == "mock" && !s.development {
		return nil, catalog.RuntimeUnsupported, "Mock subtitles are available only in development."
	}
	if adapter, ok := providerRegistry[key]; ok {
		return adapter, catalog.RuntimeSupported, entry.RuntimeMessage
	}
	if adapter, ok := providers.AdapterFor(key); ok {
		return registeredProviderAdapter{adapter: adapter}, catalog.RuntimeSupported, entry.RuntimeMessage
	}
	return nil, catalog.RuntimeUnsupported, "This installation has no adapter for this provider."
}

func canonicalProviderKey(providerType string) string {
	key := strings.ToLower(strings.TrimSpace(providerType))
	if key == "opensubtitles" {
		return "opensubtitlescom"
	}
	return key
}

// Adapter errors can contain credential-bearing URLs or arbitrary response
// bodies. Never forward them to the settings response, job events or logs.
var providerHTTPStatus = regexp.MustCompile(`(?i)\b(?:http(?: status)?|status) ([1-5][0-9]{2})\b`)

func safeProviderError(err error) error {
	if err == nil {
		return nil
	}
	var requestErr *url.Error
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, ErrCredentialsRequired):
		return ErrCredentialsRequired
	case errors.Is(err, security.ErrOutboundURLBlocked):
		return fmt.Errorf("%w: invalid URL or host outside provider allowlist", security.ErrOutboundURLBlocked)
	case errors.Is(err, security.ErrDownloadHostClosed):
		return security.ErrDownloadHostClosed
	case errors.As(err, &requestErr):
		return errors.New("Could not reach the subtitle provider. Check the base URL and network connection.")
	case errors.Is(err, providercore.ErrCaptchaRequired):
		return fmt.Errorf("%w: provide current session cookies after solving the CAPTCHA", providercore.ErrCaptchaRequired)
	case errors.Is(err, providercore.ErrAntiCaptchaRequired):
		return fmt.Errorf("%w: configure the CAPTCHA service", providercore.ErrAntiCaptchaRequired)
	case errors.Is(err, providercore.ErrPrivateMembershipRequired):
		return fmt.Errorf("%w: provide current membership cookies", providercore.ErrPrivateMembershipRequired)
	case errors.Is(err, providercore.ErrReleaseProvenanceRequired):
		return fmt.Errorf("%w: select media from this provider's tracker", providercore.ErrReleaseProvenanceRequired)
	}
	if match := providerHTTPStatus.FindStringSubmatch(err.Error()); match != nil {
		switch match[1] {
		case "401", "403":
			return fmt.Errorf("Subtitle provider rejected access (HTTP %s). Check credentials and membership.", match[1])
		case "429":
			return errors.New("Subtitle provider rate limit reached (HTTP 429). Try again later.")
		default:
			return fmt.Errorf("Subtitle provider returned HTTP %s. Check the endpoint and try again.", match[1])
		}
	}
	if errors.Is(err, providercore.ErrProviderPrerequisiteMissing) {
		return fmt.Errorf("%w: check required fields, credentials and media identifiers", providercore.ErrProviderPrerequisiteMissing)
	}
	if strings.Contains(err.Error(), "too large") || strings.Contains(err.Error(), "size limit") {
		return errors.New("Subtitle provider response was too large. Choose a smaller download.")
	}
	return fmt.Errorf("%w: check the service URL, credentials and quota", providercore.ErrProviderBrokenUpstream)
}
