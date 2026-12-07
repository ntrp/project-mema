package config

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestLoadStructuredDatabaseFileWithFieldOverrides(t *testing.T) {
	isolateConfig(t)
	writeConfig(t, "mema.yaml", `database:
  host: file.example
  port: 5544
  name: file/database
  user: file@user
  password: 'file:p@ss#word'
  sslmode: require
`)
	cfg := loadConfig(t)
	want := databaseFields{"file.example", 5544, "file/database", "file@user", "file:p@ss#word", true}
	assertDatabase(t, cfg.DatabaseURL, want)

	t.Setenv("DB_PORT", "6432")
	t.Setenv("DB_PASSWORD", "env:p@ss#word")
	want.port, want.password = 6432, "env:p@ss#word"
	assertDatabase(t, loadConfig(t).DatabaseURL, want)
}

func TestLoadDatabaseFromEnvironmentWithDefaults(t *testing.T) {
	isolateConfig(t)
	t.Setenv("DB_HOST", "::1")
	t.Setenv("DB_NAME", "env-db")
	if got := loadConfig(t); got.DatabaseURL != "" {
		t.Fatal("Load configured an incomplete structured database")
	}
	t.Setenv("DB_USER", "env-user")
	assertDatabase(t, loadConfig(t).DatabaseURL, databaseFields{"::1", 5432, "env-db", "env-user", "", true})
}

func TestLoadDatabaseURLPrecedence(t *testing.T) {
	isolateConfig(t)
	writeConfig(t, "mema.yaml", "database: {host: file.example, name: file-db, user: file-user}")
	t.Setenv("DB_HOST", "env.example")
	t.Setenv("DB_PORT", "not-used")
	const connection = "postgresql://url-user@url.example/url-db?sslmode=disable"
	t.Setenv("DATABASE_URL", connection)
	if got := loadConfig(t); got.DatabaseURL != connection {
		t.Fatal("DATABASE_URL did not take precedence over structured YAML and DB_* env")
	}
}

func TestLoadFieldOverridesForLegacyDatabaseURL(t *testing.T) {
	isolateConfig(t)
	const file = "postgresql://file-user:file-password@file.example:5544/file-db?database=file-query-db&sslmode=require&application_name=mema"
	writeConfig(t, "mema.yaml", "database_url: '"+file+"'")
	if got := loadConfig(t); got.DatabaseURL != file {
		t.Fatal("Load did not retain the legacy file URL")
	}
	t.Setenv("DB_HOST", "env.example")
	t.Setenv("DB_NAME", "env-db")
	t.Setenv("DB_USER", "env-user")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_SSLMODE", "disable")
	parsed := assertDatabase(t, loadConfig(t).DatabaseURL, databaseFields{"env.example", 5544, "env-db", "env-user", "", false})
	if parsed.RuntimeParams["application_name"] != "mema" {
		t.Fatal("Load dropped an unrelated legacy URL option")
	}
}

func TestLoadFieldOverridesForLegacyKeywordValueConnectionString(t *testing.T) {
	isolateConfig(t)
	writeConfig(t, "mema.yaml", `database_url: "host=file.example dbname=file-db user=file-user password=file-password sslmode=disable"`)
	t.Setenv("DB_PORT", "5544")
	t.Setenv("DB_PASSWORD", `with ' and \`)
	assertDatabase(t, loadConfig(t).DatabaseURL, databaseFields{"file.example", 5544, "file-db", "file-user", `with ' and \`, false})
}

type databaseFields struct {
	host     string
	port     uint16
	name     string
	user     string
	password string
	tls      bool
}

func assertDatabase(t *testing.T, connection string, want databaseFields) *pgconn.Config {
	t.Helper()
	parsed, err := pgconn.ParseConfig(connection)
	if connection == "" || err != nil {
		t.Fatal("Load did not return a usable PostgreSQL connection string")
	}
	got := databaseFields{parsed.Host, parsed.Port, parsed.Database, parsed.User, parsed.Password, parsed.TLSConfig != nil}
	if got != want {
		t.Fatal("Load returned unexpected PostgreSQL connection settings")
	}
	return parsed
}
