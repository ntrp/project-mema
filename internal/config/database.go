package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

type databaseSettings struct {
	Host     string  `yaml:"host"`
	Port     *string `yaml:"port"`
	Name     string  `yaml:"name"`
	User     string  `yaml:"user"`
	Password string  `yaml:"password"`
	SSLMode  string  `yaml:"sslmode"`
}

func (c fileConfig) loadDatabase() (string, error) {
	var settings url.Values
	var legacy string
	if c.DatabaseURL != nil {
		if c.Database != nil {
			return "", errors.New("config file cannot specify both database_url and database")
		}
		legacy = *c.DatabaseURL
		if err := validateConnection(legacy, "config file database_url"); err != nil {
			return "", err
		}
	} else if c.Database != nil {
		db := c.Database
		settings = url.Values{
			"host": {db.Host}, "dbname": {db.Name}, "user": {db.User},
			"password": {db.Password}, "sslmode": {db.SSLMode},
		}
		if db.Port != nil {
			settings.Set("port", *db.Port)
		}
		if err := validateDatabaseFields(settings, "config file database.port", "config file database.sslmode"); err != nil {
			return "", err
		}
	}

	if connection := os.Getenv("DATABASE_URL"); connection != "" {
		return connection, validateConnection(connection, "DATABASE_URL")
	}
	overrides, err := databaseEnv()
	if err != nil {
		return "", err
	}
	if legacy != "" {
		if len(overrides) == 0 {
			return legacy, nil
		}
		connection := overrideConnection(legacy, overrides)
		return connection, validateConnection(connection, "database connection with DB_* overrides")
	}

	return structuredConnection(settings, overrides)
}

func databaseEnv() (url.Values, error) {
	overrides := url.Values{}
	for _, field := range []struct{ env, key string }{
		{"DB_HOST", "host"}, {"DB_PORT", "port"}, {"DB_NAME", "dbname"},
		{"DB_USER", "user"}, {"DB_PASSWORD", "password"}, {"DB_SSLMODE", "sslmode"},
	} {
		if value, present := os.LookupEnv(field.env); present && (value != "" || field.key == "password") {
			overrides.Set(field.key, value)
		}
	}
	return overrides, validateDatabaseFields(overrides, "DB_PORT", "DB_SSLMODE")
}

func structuredConnection(settings, overrides url.Values) (string, error) {
	if settings == nil {
		settings = url.Values{}
	}
	for key, value := range overrides {
		settings[key] = value
	}
	if settings.Get("host") == "" || settings.Get("dbname") == "" || settings.Get("user") == "" {
		return "", nil
	}
	if !settings.Has("port") {
		settings.Set("port", "5432")
	}
	host := strings.Trim(settings.Get("host"), "[]")
	connection := url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(host, settings.Get("port")),
		Path:   "/" + settings.Get("dbname"),
		User:   url.User(settings.Get("user")),
	}
	if password := settings.Get("password"); password != "" {
		connection.User = url.UserPassword(settings.Get("user"), password)
	}
	if sslmode := settings.Get("sslmode"); sslmode != "" {
		connection.RawQuery = url.Values{"sslmode": {sslmode}}.Encode()
	}
	dsn := connection.String()
	return dsn, validateConnection(dsn, "structured database settings")
}

func validateDatabaseFields(settings url.Values, portName, sslName string) error {
	if settings.Has("port") {
		port, err := strconv.ParseUint(settings.Get("port"), 10, 16)
		if err != nil || port == 0 {
			return fmt.Errorf("invalid %s: expected a port from 1 to 65535", portName)
		}
	}
	switch settings.Get("sslmode") {
	case "", "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return nil
	default:
		return fmt.Errorf("invalid %s: expected a PostgreSQL SSL mode", sslName)
	}
}

func isConnectionURL(connection string) bool {
	return strings.HasPrefix(connection, "postgres://") || strings.HasPrefix(connection, "postgresql://")
}

func validateConnection(connection, source string) error {
	if connection == "" {
		return nil
	}
	invalid := fmt.Errorf("invalid %s: expected a PostgreSQL connection string", source)
	if isConnectionURL(connection) {
		parsed, err := url.Parse(connection)
		if err != nil || parsed.Fragment != "" {
			return invalid
		}
		if _, err := url.ParseQuery(parsed.RawQuery); err != nil {
			return invalid
		}
	}
	if _, err := pgconn.ParseConfig(connection); err != nil {
		// Parse errors can contain the connection string, including credentials.
		return invalid
	}
	return nil
}

// The PostgreSQL driver gives URL query parameters and later keyword/value pairs precedence.
func overrideConnection(connection string, overrides url.Values) string {
	if isConnectionURL(connection) {
		parsed, _ := url.Parse(connection) // Validated before applying overrides.
		query := parsed.Query()
		if overrides.Has("dbname") {
			query.Del("database") // pgx accepts both names for the same setting.
		}
		for key, value := range overrides {
			query[key] = value
		}
		parsed.RawQuery = query.Encode()
		return parsed.String()
	}
	escape := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	for key, value := range overrides {
		connection += " " + key + "='" + escape.Replace(value[0]) + "'"
	}
	return connection
}
