package config

import "os"

type Config struct {
	Env                string
	HTTPAddr           string
	DatabaseURL        string
	RedisAddr          string
	RedisPassword      string
	CORSAllowedOrigins string
	SupabaseJWKSURL    string
	SupabaseIssuer     string
	AdminToken         string
}

func Load() Config {
	return Config{
		Env:                env("API_ENV", "local"),
		HTTPAddr:           env("API_HTTP_ADDR", ":8080"),
		DatabaseURL:        env("DATABASE_URL", "postgres://cpjourney:cpjourney@localhost:5432/cpjourney?sslmode=disable"),
		RedisAddr:          env("REDIS_ADDR", "localhost:6379"),
		RedisPassword:      env("REDIS_PASSWORD", ""),
		CORSAllowedOrigins: env("API_CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
		SupabaseJWKSURL:    env("SUPABASE_JWKS_URL", ""),
		SupabaseIssuer:     env("SUPABASE_ISSUER", ""),
		AdminToken:         env("ADMIN_TOKEN", ""),
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
