package config

import "os"

type Config struct {
	AppName           string
	Port              string
	PublicURL         string
	APIKey            string
	DBPath            string
	SessionsDBPath    string
	SiteDir           string
	LegacyDir         string
	LegacyAPIURL      string
	LegacyAPIHost     string
	LegacyAPIKey      string
	LegacyCRMURL      string
	JWTSecret         string
	ChatwootAPIURL    string
	ChatwootAPIToken  string
	ChatwootAccountID string
}

func Load() Config {
	return Config{
		AppName:           env("APP_NAME", "API iau2"),
		Port:              env("PORT", "3005"),
		PublicURL:         env("PUBLIC_URL", "http://localhost:8085"),
		APIKey:            env("API_KEY", "change-me"),
		DBPath:            env("DB_PATH", "./artifacts/data.db"),
		SessionsDBPath:    env("SESSIONS_DB_PATH", "./artifacts/sessions.db"),
		SiteDir:           env("SITE_DIR", "./web"),
		LegacyDir:         env("LEGACY_DIR", "./public"),
		LegacyAPIURL:      env("LEGACY_API_URL", "https://127.0.0.1"),
		LegacyAPIHost:     env("LEGACY_API_HOST", "api.iau2.com.br"),
		LegacyAPIKey:      env("LEGACY_API_KEY", ""),
		LegacyCRMURL:      env("LEGACY_CRM_URL", "http://127.0.0.1:4002"),
		JWTSecret:         env("JWT_SECRET", "dev-secret-change-me"),
		ChatwootAPIURL:    env("CHATWOOT_API_URL", "https://chatwoot.automacoescomerciais.com.br"),
		ChatwootAPIToken:  env("CHATWOOT_API_TOKEN", ""),
		ChatwootAccountID: env("CHATWOOT_ACCOUNT_ID", "1"),
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
