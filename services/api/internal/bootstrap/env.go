package bootstrap

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from a local .env file when present.
// It searches the current directory and up to two parent directories so the
// monorepo root .env is found even when running from services/api.
func LoadEnv() error {
	candidates := []string{
		".env",
		filepath.Join("..", ".env"),
		filepath.Join("..", "..", ".env"),
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return godotenv.Load(path)
		}
	}

	// No .env found — production will use real env vars
	return nil
}
