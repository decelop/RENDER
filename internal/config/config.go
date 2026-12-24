package config

import (
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort             string
	AppEnv              string
	DBHost              string
	DBPort              string
	DBUser              string
	DBPassword          string
	DBName              string
	DBSSLMode           string
	DatabaseURL         string
	JWTSecret           string
	JWTAccessTTLMinutes int
	JWTRefreshTTLDays   int
	CodeTimeoutSeconds  int
	CodeMemoryLimitMB   int
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	_ = godotenv.Load("configs/.env")

	appPort := getEnv("APP_PORT", "")
	if appPort == "" {
		appPort = getEnv("PORT", "8080")
	}

	cfg := &Config{
		AppPort:             appPort,
		AppEnv:              getEnv("APP_ENV", "development"),
		DBHost:              getEnv("DB_HOST", "127.0.0.1"),
		DBPort:              getEnv("DB_PORT", "5433"),
		DBUser:              getEnv("DB_USER", "postgres"),
		DBPassword:          getEnv("DB_PASSWORD", "postgres"),
		DBName:              getEnv("DB_NAME", "go_roadmap"),
		DBSSLMode:           getEnv("DB_SSLMODE", "disable"),
		DatabaseURL:         firstNonEmpty(getEnv("DATABASE_URL", ""), getEnv("DATABASE_INTERNAL_URL", "")),
		JWTSecret:           getEnv("JWT_SECRET", "super-secret-key-change-me-in-production-please-32chars"),
		JWTAccessTTLMinutes: getEnvAsInt("JWT_ACCESS_TTL_MINUTES", 60),
		JWTRefreshTTLDays:   getEnvAsInt("JWT_REFRESH_TTL_DAYS", 7),
		CodeTimeoutSeconds:  getEnvAsInt("CODE_TIMEOUT_SECONDS", 8),
		CodeMemoryLimitMB:   getEnvAsInt("CODE_MEMORY_LIMIT_MB", 128),
	}

	if cfg.DatabaseURL != "" {
		applyDatabaseURL(cfg, cfg.DatabaseURL)
	}

	return cfg, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func applyDatabaseURL(cfg *Config, raw string) {
	u, err := url.Parse(raw)
	if err != nil {
		return
	}
	if u.User != nil {
		cfg.DBUser = u.User.Username()
		if p, ok := u.User.Password(); ok {
			cfg.DBPassword = p
		}
	}
	if host := u.Hostname(); host != "" {
		cfg.DBHost = host
	}
	if port := u.Port(); port != "" {
		cfg.DBPort = port
	}
	if path := strings.TrimPrefix(u.Path, "/"); path != "" {
		cfg.DBName = path
	}
	if ssl := u.Query().Get("sslmode"); ssl != "" {
		cfg.DBSSLMode = ssl
	} else if cfg.AppEnv == "production" || strings.Contains(cfg.DBHost, "render.com") || strings.HasPrefix(cfg.DBHost, "dpg-") {
		cfg.DBSSLMode = "require"
	}
}

func (c *Config) DSN() string {
	if c.DatabaseURL != "" {
		if strings.Contains(c.DatabaseURL, "sslmode=") {
			return c.DatabaseURL
		}
		sep := "?"
		if strings.Contains(c.DatabaseURL, "?") {
			sep = "&"
		}
		mode := c.DBSSLMode
		if mode == "" {
			mode = "require"
		}
		return c.DatabaseURL + sep + "sslmode=" + mode
	}
	userInfo := url.UserPassword(c.DBUser, c.DBPassword).String()
	return "postgres://" + userInfo + "@" + c.DBHost + ":" + c.DBPort + "/" + c.DBName + "?sslmode=" + c.DBSSLMode
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
