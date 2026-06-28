package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAppPort = "8080"
	defaultAppEnv  = "local"
	defaultDBHost  = "localhost"
	defaultDBPort  = 5432
	defaultDBName  = "bds"
	defaultDBUser  = "postgres"
	defaultDBPass  = "masterkey"
	defaultDBSSL   = "disable"
)

type Config struct {
	AppPort            string
	DatabaseURL        string
	Database           DatabaseConfig
	AppEnv             string
	SessionTTL         time.Duration
	CORSAllowedOrigins []string
	UploadDir          string
	MaxUploadBytes     int64
}

type DatabaseConfig struct {
	URL      string `json:"url"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
	SSLMode  string `json:"sslMode"`
}

type fileConfig struct {
	AppPort            string         `json:"appPort"`
	AppEnv             string         `json:"appEnv"`
	SessionTTL         string         `json:"sessionTtl"`
	CORSAllowedOrigins []string       `json:"corsAllowedOrigins"`
	UploadDir          string         `json:"uploadDir"`
	MaxUploadBytes     int64          `json:"maxUploadBytes"`
	Database           DatabaseConfig `json:"database"`
}

func Load(envPath string) (Config, error) {
	if err := loadDotEnv(envPath); err != nil {
		return Config{}, err
	}

	fileCfg, hasFileCfg, err := loadJSONConfig(getEnv("CONFIG_JSON_PATH", "config.json"))
	if err != nil {
		return Config{}, err
	}

	databaseCfg := defaultDatabaseConfig()
	if databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); databaseURL != "" {
		databaseCfg.URL = databaseURL
	}
	if hasFileCfg {
		databaseCfg = mergeDatabaseConfig(databaseCfg, fileCfg.Database)
	}

	databaseURL, err := databaseCfg.ConnectionURL()
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppPort:            pickString(fileCfg.AppPort, getEnv("APP_PORT", defaultAppPort)),
		DatabaseURL:        databaseURL,
		Database:           databaseCfg,
		AppEnv:             pickString(fileCfg.AppEnv, getEnv("APP_ENV", defaultAppEnv)),
		CORSAllowedOrigins: pickStrings(fileCfg.CORSAllowedOrigins, splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:8081,http://localhost:19006"))),
		UploadDir:          pickString(fileCfg.UploadDir, getEnv("UPLOAD_DIR", "uploads")),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("database connection is required")
	}
	cfg.SessionTTL, err = time.ParseDuration(pickString(fileCfg.SessionTTL, getEnv("SESSION_TTL", "720h")))
	if err != nil || cfg.SessionTTL <= 0 {
		return Config{}, errors.New("SESSION_TTL must be a positive duration")
	}
	cfg.MaxUploadBytes = fileCfg.MaxUploadBytes
	if cfg.MaxUploadBytes == 0 {
		cfg.MaxUploadBytes, err = strconv.ParseInt(getEnv("MAX_UPLOAD_BYTES", "5242880"), 10, 64)
	}
	if err != nil || cfg.MaxUploadBytes <= 0 {
		return Config{}, errors.New("MAX_UPLOAD_BYTES must be positive")
	}

	return cfg, nil
}

func (c DatabaseConfig) ConnectionURL() (string, error) {
	if c.URL != "" {
		return c.URL, nil
	}
	if c.Host == "" || c.Port == 0 || c.Name == "" || c.User == "" {
		return "", errors.New("database host, port, name and user are required")
	}

	databaseURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   fmt.Sprintf("%s:%d", c.Host, c.Port),
		Path:   "/" + c.Name,
	}
	query := databaseURL.Query()
	query.Set("sslmode", pickString(c.SSLMode, defaultDBSSL))
	databaseURL.RawQuery = query.Encode()

	return databaseURL.String(), nil
}

func defaultDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:     defaultDBHost,
		Port:     defaultDBPort,
		Name:     defaultDBName,
		User:     defaultDBUser,
		Password: defaultDBPass,
		SSLMode:  defaultDBSSL,
	}
}

func mergeDatabaseConfig(base, override DatabaseConfig) DatabaseConfig {
	if override.URL != "" {
		base.URL = override.URL
	}
	if override.URL == "" && hasDatabaseFields(override) {
		base.URL = ""
	}
	if override.Host != "" {
		base.Host = override.Host
	}
	if override.Port != 0 {
		base.Port = override.Port
	}
	if override.Name != "" {
		base.Name = override.Name
	}
	if override.User != "" {
		base.User = override.User
	}
	if override.Password != "" {
		base.Password = override.Password
	}
	if override.SSLMode != "" {
		base.SSLMode = override.SSLMode
	}
	return base
}

func hasDatabaseFields(cfg DatabaseConfig) bool {
	return cfg.Host != "" || cfg.Port != 0 || cfg.Name != "" || cfg.User != "" || cfg.Password != "" || cfg.SSLMode != ""
}

func loadJSONConfig(path string) (fileConfig, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fileConfig{}, false, nil
		}
		return fileConfig{}, false, err
	}
	defer file.Close()

	var cfg fileConfig
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return fileConfig{}, false, err
	}
	return cfg, true, nil
}

func splitCSV(value string) []string {
	items := strings.Split(value, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func pickString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func pickStrings(value, fallback []string) []string {
	if len(value) == 0 {
		return fallback
	}
	return value
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}

	return scanner.Err()
}
