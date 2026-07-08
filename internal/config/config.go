package config

import "os"

type Config struct {
	Port                    string
	WhatsAppVerifyToken     string
	WhatsAppAccessToken     string
	WhatsAppPhoneNumberID   string
	WhatsAppGraphAPIVersion string
	BaseURL                 string
	JWTSecret               string
	StoreDriver             string
	DatabaseURL             string
}

func Load() Config {
	return Config{
		Port:                    getEnv("PORT", "8080"),
		WhatsAppVerifyToken:     getEnv("WHATSAPP_VERIFY_TOKEN", "change-me"),
		WhatsAppAccessToken:     getEnv("WHATSAPP_ACCESS_TOKEN", ""),
		WhatsAppPhoneNumberID:   getEnv("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppGraphAPIVersion: getEnv("WHATSAPP_GRAPH_API_VERSION", "v20.0"),
		BaseURL:                 getEnv("BASE_URL", "http://localhost:8080"),
		JWTSecret:               getEnv("JWT_SECRET", "change-me-super-secret"),
		StoreDriver:             getEnv("STORE_DRIVER", "postgres"),
		DatabaseURL:             getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/whatsmarket?sslmode=disable"),
	}
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
