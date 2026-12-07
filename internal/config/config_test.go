package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	isolateConfig(t)
	t.Setenv("PGHOST", "unused-postgres.example")
	want := Config{
		Addr: ":18080", AppEnv: "development", WebDir: "web/build", MediaDataDir: ".data/media",
		Version: "0.0.0-dev", Commit: "dev", SourceURL: "Not configured", SessionTTL: 24 * time.Hour,
	}
	if got := loadConfig(t); got != want || !got.IsDevelopment() {
		t.Fatal("Load did not return development defaults with an empty DatabaseURL")
	}
}

func TestLoadYAMLAndEnvironmentPrecedence(t *testing.T) {
	isolateConfig(t)
	writeConfig(t, "mema.yaml", `addr: '127.0.0.1:19090'
app_env: staging
web_dir: /file/web
media_data_dir: /file/media
app_version: 1.2.3
app_commit: file
app_source_url: https://file.example/source
session_ttl: 2h30m
`)
	want := Config{
		Addr: "127.0.0.1:19090", AppEnv: "staging", WebDir: "/file/web", MediaDataDir: "/file/media",
		Version: "1.2.3", Commit: "file", SourceURL: "https://file.example/source", SessionTTL: 150 * time.Minute,
	}
	t.Setenv("APP_SOURCE_URL", "")
	if got := loadConfig(t); got != want || got.IsDevelopment() {
		t.Fatal("Load did not apply all YAML fields")
	}

	t.Setenv("ADDR", "127.0.0.1:29090")
	t.Setenv("APP_ENV", "production")
	t.Setenv("WEB_DIR", "/env/web")
	t.Setenv("MEDIA_DATA_DIR", "/env/media")
	t.Setenv("APP_VERSION", "4.5.6")
	t.Setenv("APP_COMMIT", "env")
	t.Setenv("APP_SOURCE_URL", "https://env.example/source")
	t.Setenv("SESSION_TTL", "3h")
	want = Config{
		Addr: "127.0.0.1:29090", AppEnv: "production", WebDir: "/env/web", MediaDataDir: "/env/media",
		Version: "4.5.6", Commit: "env", SourceURL: "https://env.example/source", SessionTTL: 3 * time.Hour,
	}
	if got := loadConfig(t); got != want || got.IsDevelopment() {
		t.Fatal("Load did not apply all environment overrides")
	}
}

func TestLoadExplicitFile(t *testing.T) {
	isolateConfig(t)
	writeConfig(t, "mema.yaml", "app_env: default-file\n")
	path := filepath.Join(t.TempDir(), "explicit.yaml")
	t.Setenv("MEMA_CONFIG_FILE", path)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "open config file") {
		t.Fatal("Load did not report the missing explicit file")
	}
	writeConfig(t, path, "app_env: [")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "invalid config file") {
		t.Fatal("Load did not reject malformed YAML in the explicit file")
	}
	writeConfig(t, path, "app_env: explicit-file\n")
	if got := loadConfig(t); got.AppEnv != "explicit-file" || got.Addr != ":18080" {
		t.Fatal("Load did not apply the explicit file over defaults")
	}
}

func TestLoadRejectsInvalidConfigurationWithoutEchoingValues(t *testing.T) {
	const secret = "not-for-the-error"
	for _, tc := range []struct{ name, yaml, env, value, want string }{
		{name: "malformed YAML", yaml: "database: [" + secret, want: "invalid config file"},
		{name: "unknown key", yaml: "unexpected: " + secret, want: "invalid config file"},
		{name: "unknown database key", yaml: "database: {unexpected: " + secret + "}", want: "invalid config file"},
		{name: "duplicate key", yaml: "addr: ':80'\naddr: ':81'", want: "invalid config file"},
		{name: "multiple documents", yaml: "---\n{}\n---\n{}", want: "single YAML document"},
		{name: "YAML type mismatch", yaml: "database: " + secret, want: "invalid config file"},
		{name: "YAML duration syntax", yaml: "session_ttl: " + secret, want: "invalid config file"},
		{name: "nonpositive YAML duration", yaml: "session_ttl: 0s", want: "session_ttl"},
		{name: "invalid YAML bind address", yaml: "addr: 'localhost:65536'", want: "addr"},
		{name: "invalid YAML port", yaml: "database: {port: 0}", want: "database.port"},
		{name: "invalid YAML SSL mode", yaml: "database: {sslmode: " + secret + "}", want: "database.sslmode"},
		{name: "both DB forms", yaml: "database_url: 'postgres://file.example/db'\ndatabase: {}", want: "both database_url and database"},
		{name: "invalid file URL", yaml: "database_url: 'postgres://user:" + secret + "@file.example:bad/db'", want: "database_url"},
		{name: "invalid env URL", env: "DATABASE_URL", value: "postgres://user:" + secret + "@file.example:bad/db", want: "DATABASE_URL"},
		{name: "invalid env URL query", env: "DATABASE_URL", value: "postgres://file.example/db?password=" + secret + "%", want: "DATABASE_URL"},
		{name: "invalid env DSN", env: "DATABASE_URL", value: "invalid " + secret, want: "DATABASE_URL"},
		{name: "invalid env port", env: "DB_PORT", value: secret, want: "DB_PORT"},
		{name: "invalid env SSL mode", env: "DB_SSLMODE", value: secret, want: "DB_SSLMODE"},
		{name: "invalid env address", env: "ADDR", value: secret, want: "ADDR"},
		{name: "invalid env duration", env: "SESSION_TTL", value: secret, want: "SESSION_TTL"},
		{name: "negative env duration", env: "SESSION_TTL", value: "-1h", want: "SESSION_TTL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateConfig(t)
			if tc.yaml != "" {
				writeConfig(t, "mema.yaml", tc.yaml)
			}
			if tc.env != "" {
				t.Setenv(tc.env, tc.value)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected a config error identifying %q", tc.want)
			}
			if strings.Contains(err.Error(), secret) {
				t.Fatal("configuration error exposed a value")
			}
		})
	}
}

func isolateConfig(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, key := range []string{
		"MEMA_CONFIG_FILE", "ADDR", "APP_ENV", "WEB_DIR", "MEDIA_DATA_DIR", "APP_VERSION",
		"APP_COMMIT", "APP_SOURCE_URL", "SESSION_TTL", "DATABASE_URL", "DB_HOST",
		"DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "DB_SSLMODE", "PGSSLMODE",
		"PGPASSWORD", "PGPORT", "PGSERVICE",
	} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PGPASSFILE", filepath.Join(t.TempDir(), "nonexistent-pgpass"))
}

func writeConfig(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func loadConfig(t *testing.T) Config {
	t.Helper()
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
