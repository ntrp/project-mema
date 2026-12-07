package config

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Addr         string        `yaml:"addr"`
	AppEnv       string        `yaml:"app_env"`
	DatabaseURL  string        `yaml:"-"`
	MediaDataDir string        `yaml:"media_data_dir"`
	WebDir       string        `yaml:"web_dir"`
	Version      string        `yaml:"app_version"`
	Commit       string        `yaml:"app_commit"`
	SourceURL    string        `yaml:"app_source_url"`
	SessionTTL   time.Duration `yaml:"session_ttl"`
}

type fileConfig struct {
	Config      `yaml:",inline"`
	DatabaseURL *string           `yaml:"database_url"`
	Database    *databaseSettings `yaml:"database"`
}

func Load() (Config, error) {
	file := fileConfig{Config: Config{
		Addr:         ":18080",
		AppEnv:       "development",
		MediaDataDir: ".data/media",
		WebDir:       "web/build",
		Version:      "0.0.0-dev",
		Commit:       "dev",
		SourceURL:    "Not configured",
		SessionTTL:   24 * time.Hour,
	}}
	if err := file.load(); err != nil {
		return Config{}, err
	}
	if err := file.applyEnv(); err != nil {
		return Config{}, err
	}
	var err error
	file.Config.DatabaseURL, err = file.loadDatabase()
	if err != nil {
		return Config{}, err
	}
	return file.Config, nil
}

func (c Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

func (c *fileConfig) load() error {
	path := os.Getenv("MEMA_CONFIG_FILE")
	optional := path == ""
	if optional {
		path = "mema.yaml"
	}
	f, err := os.Open(path)
	if optional && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	decoder := yaml.NewDecoder(f)
	decoder.KnownFields(true)
	if err := decoder.Decode(c); errors.Is(err, io.EOF) {
		return nil
	} else if err != nil {
		// YAML decoder errors may quote values, including credentials.
		return errors.New("invalid config file: expected YAML with only supported keys and value types")
	}
	var extra any
	if !errors.Is(decoder.Decode(&extra), io.EOF) {
		return errors.New("invalid config file: expected a single YAML document")
	}
	if !validAddr(c.Addr) {
		return errors.New("invalid config file addr: expected host:port")
	}
	if c.SessionTTL <= 0 {
		return errors.New("invalid config file session_ttl: expected a positive duration")
	}
	return nil
}

func (c *Config) applyEnv() error {
	if addr := os.Getenv("ADDR"); addr != "" {
		if !validAddr(addr) {
			return errors.New("invalid ADDR: expected host:port")
		}
		c.Addr = addr
	}
	for name, field := range map[string]*string{
		"APP_ENV":        &c.AppEnv,
		"MEDIA_DATA_DIR": &c.MediaDataDir,
		"WEB_DIR":        &c.WebDir,
		"APP_VERSION":    &c.Version,
		"APP_COMMIT":     &c.Commit,
		"APP_SOURCE_URL": &c.SourceURL,
	} {
		if value := os.Getenv(name); value != "" {
			*field = value
		}
	}
	if value := os.Getenv("SESSION_TTL"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return errors.New("invalid SESSION_TTL: expected a positive duration")
		}
		c.SessionTTL = parsed
	}
	return nil
}

func validAddr(addr string) bool {
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return false
	}
	_, err = net.LookupPort("tcp", port)
	return err == nil
}
