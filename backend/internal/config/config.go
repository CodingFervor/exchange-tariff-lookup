package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime configuration, sourced from environment variables with
// sensible defaults so the server runs with zero configuration.
type Config struct {
	Port            int
	FrankfurterBase string
	CacheTTL        time.Duration
	// AllowedOrigins is a comma-separated list; "*" allows all (fine for an
	// open public API, but narrow it in production).
	AllowedOrigins string
}

func Load() Config {
	return Config{
		Port:            envInt("PORT", 8080),
		FrankfurterBase: envStr("FRANKFURTER_BASE", "https://api.frankfurter.dev/v1"),
		CacheTTL:        time.Duration(envInt("CACHE_TTL_MINUTES", 30)) * time.Minute,
		AllowedOrigins:  envStr("ALLOWED_ORIGINS", "*"),
	}
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
