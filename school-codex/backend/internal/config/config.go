package config

import "os"

// AppConfig centralizes environment-driven settings so the app can be
// configured without changing code.
type AppConfig struct {
	AppName        string
	Port           string
	FrontendOrigin string
}

// Load reads configuration from environment variables and falls back to
// sensible local-development defaults.
func Load() AppConfig {
	return AppConfig{
		AppName:        getEnv("APP_NAME", "School System"),
		Port:           getEnv("PORT", "8080"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
	}
}

// ServerAddress returns the address format Gin expects.
func (c AppConfig) ServerAddress() string {
	return ":" + c.Port
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
