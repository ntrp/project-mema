package httpapi

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"media-manager/internal/storage"
)

type setupCheck struct {
	id, success string
	failure     func(context.Context, *storage.SettingsStore) string
	optional    bool
}

func (s *Server) setupChecks() []setupCheck {
	return []setupCheck{
		{"roots", "Movie and series roots and any saved path mappings are accessible", setupLibraryFailure, false},
		{"tmdb", "An enabled TMDB provider passed its connection test", s.setupTMDBFailure, false},
		{"indexer", "An enabled indexer passed its connection test", s.setupIndexerFailure, true},
		{"downloadClient", "An enabled download client passed its connection test", s.setupDownloadClientFailure, true},
	}
}

// setupSteps runs all checks for legacy completion only.
func (s *Server) setupSteps(ctx context.Context, settings *storage.SettingsStore) ([]SetupStep, error) {
	checks := s.setupChecks()
	steps := make([]SetupStep, 0, len(checks))
	for _, check := range checks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		steps = append(steps, check.run(ctx, settings))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return steps, nil
}

func (check setupCheck) run(ctx context.Context, settings *storage.SettingsStore) SetupStep {
	problem := check.failure(ctx, settings)
	if problem != "" {
		return SetupStep{Id: check.id, Message: problem}
	}
	return SetupStep{Id: check.id, Ok: true, Message: check.success}
}

// Only report fixed messages: connection-test results may include URLs or credentials.
func (s *Server) setupTMDBFailure(ctx context.Context, settings *storage.SettingsStore) string {
	providers, err := settings.ListMetadataProviders(ctx)
	if err != nil {
		return "Could not read metadata provider settings"
	}
	for _, provider := range providers {
		if provider.Enabled && provider.Type == "tmdb" && s.metadata != nil &&
			s.metadata.Test(ctx, metadataProviderConfig(provider)).Success {
			return ""
		}
	}
	return "Enable a TMDB provider with working credentials and connection"
}

func (s *Server) setupIndexerFailure(ctx context.Context, settings *storage.SettingsStore) string {
	indexers, err := settings.ListIndexers(ctx)
	if err != nil {
		return "Could not read indexer settings"
	}
	for _, indexer := range indexers {
		if indexer.Enabled && s.indexers != nil && s.indexers.Test(ctx, indexerConfig(indexer)).Success {
			return ""
		}
	}
	return "Enable an indexer that passes its connection test"
}

func (s *Server) setupDownloadClientFailure(ctx context.Context, settings *storage.SettingsStore) string {
	clients, err := settings.ListDownloadClients(ctx)
	if err != nil {
		return "Could not read download client settings"
	}
	for _, client := range clients {
		if client.Enabled && s.downloadClients != nil && s.downloadClients.Test(ctx, downloadClientConfig(client)).Success {
			return ""
		}
	}
	return "Enable a download client that passes its connection test"
}

func setupLibraryFailure(ctx context.Context, settings *storage.SettingsStore) string {
	folders, err := settings.ListLibraryFolders(ctx)
	if err != nil {
		return "Could not read root folder settings"
	}
	hasMovie := false
	hasSeries := false
	for _, folder := range folders {
		if !setupAccessibleDirectory(folder.Path) {
			continue
		}
		if folder.Kind == "movie" {
			hasMovie = true
		}
		if folder.Kind == "series" {
			hasSeries = true
		}
	}
	if hasMovie && hasSeries {
		mappings, err := settings.ListPathMappings(ctx)
		if err != nil {
			return "Could not read path mappings"
		}
		for i, mapping := range mappings {
			if !setupAccessibleDirectory(mapping.AppPath) {
				return fmt.Sprintf("Path mapping row %d has an inaccessible app folder. Correct or remove it in Path Mappings.", i+1)
			}
		}
		return ""
	}
	if !hasMovie && !hasSeries {
		return "Configure at least one accessible movie root and one accessible series root folder"
	}
	if !hasMovie {
		return "Configure at least one accessible movie root folder"
	}
	return "Configure at least one accessible series root folder"
}

func setupAccessibleDirectory(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	// Opening and reading path/. requires both traversal and directory read access.
	directory, err := os.Open(path + string(os.PathSeparator) + ".")
	if err != nil {
		return false
	}
	defer directory.Close()
	_, err = directory.Readdirnames(1)
	return err == nil || err == io.EOF
}
