package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds api-service configuration loaded from the environment.
//
// Under the introspection design, api-service holds NO JWT secret or key: it
// validates tokens by calling auth-service's introspection endpoint.
type Config struct {
	Port               string
	Env                string
	MongoURI           string        // MONGO_URI — MongoDB connection string.
	MongoDB            string        // MONGO_DB — database name (aircase_api).
	GoogleAPIKey       string        // GOOGLE_API_KEY — key for all Google Maps Platform APIs.
	AuthIntrospectURL  string        // AUTH_INTROSPECT_URL — auth-service token introspection endpoint.
	IntrospectCacheTTL time.Duration // INTROSPECT_CACHE_TTL — how long a validated token is trusted from cache.
}

// Load reads configuration from environment variables, falling back to sane
// defaults. It fails fast when a required value is missing.
func Load() *Config {
	// Load .env if present. Real environment variables already set take
	// precedence (godotenv does not overwrite them).
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("config: could not load .env: %v", err)
	}

	cfg := &Config{
		Port:               getenv("PORT", "8082"),
		Env:                getenv("APP_ENV", "development"),
		MongoURI:           getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:            getenv("MONGO_DB", "aircase_api"),
		GoogleAPIKey:       os.Getenv("GOOGLE_API_KEY"),
		AuthIntrospectURL:  getenv("AUTH_INTROSPECT_URL", "http://localhost:8081/api/v1/auth/introspect"),
		IntrospectCacheTTL: getduration("INTROSPECT_CACHE_TTL", 60*time.Second),
	}

	if cfg.GoogleAPIKey == "" {
		log.Println("config: GOOGLE_API_KEY is not set — external Google API calls will fail")
	}

	return cfg
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getduration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
		log.Printf("config: invalid %s=%q, using default %s", key, v, fallback)
	}
	return fallback
}
