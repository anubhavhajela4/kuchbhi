package config

import "os"

type Config struct {
	Env                                 string
	HTTPAddr                            string
	DatabaseURL                         string
	RedisAddr                           string
	RedisPassword                       string
	CORSAllowedOrigins                  string
	APIPublicBaseURL                    string
	WebBaseURL                          string
	JWTSecret                           string
	GithubClientID                      string
	GithubClientSecret                  string
	GoogleClientID                      string
	GoogleClientSecret                  string
	SMTPEmail                           string
	SMTPPassword                        string
	AdminToken                          string
	OpenRouterAPIKey                    string
	AIModel                             string
	CodeChefDifficultyEnrichmentEnabled bool
	DailySchedulerEnabled               bool
	DailySchedulerTime                  string
	DailySchedulerLocation              string
	DailySchedulerRunOnStart            bool
}

func Load() Config {
	return Config{
		Env:                                 env("API_ENV", "local"),
		HTTPAddr:                            env("API_HTTP_ADDR", ":8080"),
		DatabaseURL:                         env("DATABASE_URL", "postgres://cpjourney:cpjourney@localhost:5432/cpjourney?sslmode=disable"),
		RedisAddr:                           env("REDIS_ADDR", "localhost:6379"),
		RedisPassword:                       env("REDIS_PASSWORD", ""),
		CORSAllowedOrigins:                  env("API_CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
		APIPublicBaseURL:                    env("API_PUBLIC_BASE_URL", "http://localhost:8080"),
		WebBaseURL:                          env("WEB_BASE_URL", "http://localhost:3000"),
		JWTSecret:                           env("JWT_SECRET", ""),
		GithubClientID:                      env("GITHUB_CLIENT_ID", ""),
		GithubClientSecret:                  env("GITHUB_CLIENT_SECRET", ""),
		GoogleClientID:                      env("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:                  env("GOOGLE_CLIENT_SECRET", ""),
		SMTPEmail:                           env("SMTP_EMAIL", ""),
		SMTPPassword:                        env("SMTP_PASSWORD", ""),
		AdminToken:                          env("ADMIN_TOKEN", ""),
		OpenRouterAPIKey:                    env("OPENROUTER_API_KEY", ""),
		AIModel:                             env("AI_MODEL", "openrouter/auto:free"),
		CodeChefDifficultyEnrichmentEnabled: envBool("CODECHEF_DIFFICULTY_ENRICHMENT_ENABLED", false),
		DailySchedulerEnabled:               envBool("DAILY_SCHEDULER_ENABLED", true),
		DailySchedulerTime:                  env("DAILY_SCHEDULER_TIME", "03:00"),
		DailySchedulerLocation:              env("DAILY_SCHEDULER_LOCATION", "Asia/Kolkata"),
		DailySchedulerRunOnStart:            envBool("DAILY_SCHEDULER_RUN_ON_START", false),
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	switch value {
	case "1", "true", "TRUE", "True", "yes", "YES", "Yes", "on", "ON", "On":
		return true
	case "0", "false", "FALSE", "False", "no", "NO", "No", "off", "OFF", "Off":
		return false
	default:
		return fallback
	}
}
