package bootstrap

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from the monorepo root .env when present.
// The root file is preferred so all apps share one local configuration source.
func LoadEnv() error {
	candidates := []string{
		filepath.Join("..", "..", ".env"),
		filepath.Join("..", ".env"),
		".env",
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			values, err := godotenv.Read(path)
			if err != nil {
				return err
			}

			for key, value := range values {
				if current, exists := os.LookupEnv(key); !exists || current == "" {
					if err := os.Setenv(key, value); err != nil {
						return err
					}
				}
			}

			return nil
		}
	}

	// No .env found — production will use real env vars
	return nil
}
