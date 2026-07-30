package config

import "os"

type Config struct {
	Port       string
	OIDCIssuer string
}

func Load() *Config {
	return &Config{
		Port:       getEnv("PORT", "8080"),
		OIDCIssuer: getEnv("OIDC_ISSUER", "http://localhost:9999"),
	}
}

func getEnv(key, fallback string) string {

	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
