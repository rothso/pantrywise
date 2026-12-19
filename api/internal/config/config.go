package config

import (
	"log"
	"os"
	"strings"
)

const defaultAllowedOrigins = "http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173,http://localhost:8787,http://127.0.0.1:8787"

type Config struct {
	Addr           string
	DatabaseURL    string
	AllowedOrigins []string
}

func Load() Config {
	cfg := Config{
		Addr:           getEnv("ADDR", "localhost:8080"),
		DatabaseURL:    getRequiredEnv("DATABASE_URL"),
		AllowedOrigins: parseAllowedOrigins(getEnv("CORS_ALLOWED_ORIGINS", defaultAllowedOrigins)),
	}
	return cfg
}

// parseAllowedOrigins splits a comma-separated origin list, trimming whitespace
// and dropping empty entries. It falls back to the defaults when nothing
// remains, so a set-but-empty CORS_ALLOWED_ORIGINS does not deny every origin.
func parseAllowedOrigins(raw string) []string {
	origins := make([]string, 0)
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			origins = append(origins, p)
		}
	}
	if len(origins) == 0 {
		return strings.Split(defaultAllowedOrigins, ",")
	}
	return origins
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getRequiredEnv(key string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		log.Fatalf("Missing required env: %q", key)
	}
	return val
}
