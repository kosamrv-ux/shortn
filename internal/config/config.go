package config

import "os"

// Config holds runtime configuration sourced from the environment.
type Config struct {
	// Addr is the host:port the HTTP server binds to.
	Addr string
	// DatabaseURL selects the backend: a "postgres://..." DSN uses Postgres,
	// anything else is treated as a SQLite file path.
	DatabaseURL string
	// BaseURL is used when rendering fully-qualified short links.
	BaseURL string
}

// Load reads configuration from the environment, applying defaults.
func Load() Config {
	return Config{
		Addr:        getenv("ADDR", ":8080"),
		DatabaseURL: getenv("DATABASE_URL", "shortn.db"),
		BaseURL:     getenv("BASE_URL", "http://localhost:8080"),
	}
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
