package keycloak

import (
	"os"
)

// Config holds Keycloak configuration
type Config struct {
	BaseURL      string
	Realm        string
	ClientID     string
	ClientSecret string
}

// LoadConfig loads Keycloak configuration from environment
func LoadConfig() *Config {
	return &Config{
		BaseURL:      getEnv("KEYCLOAK_URL", "http://localhost:7082"),
		Realm:        getEnv("KEYCLOAK_REALM", "gaas-platform"),
		ClientID:     getEnv("KEYCLOAK_CLIENT_ID", "gaas-backend"),
		ClientSecret: getEnv("KEYCLOAK_CLIENT_SECRET", "gaas-backend-secret"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
