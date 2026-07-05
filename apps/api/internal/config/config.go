package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port              string
	DatabaseURL       string
	OIDCIssuer        string // トークンのissクレームに入る公開URL (例: http://localhost:8081/realms/platform-lab)
	OIDCInternalURL   string // API→Keycloakの内部到達URL (例: http://keycloak:8080/realms/platform-lab)
	CORSAllowedOrigin string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:              getEnv("PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		OIDCIssuer:        os.Getenv("OIDC_ISSUER"),
		OIDCInternalURL:   os.Getenv("OIDC_INTERNAL_URL"),
		CORSAllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:3000"),
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.OIDCIssuer == "" {
		return nil, fmt.Errorf("OIDC_ISSUER is required")
	}
	if cfg.OIDCInternalURL == "" {
		// 未指定ならissuerと同じURLへ取りに行く（本番構成）
		cfg.OIDCInternalURL = cfg.OIDCIssuer
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
