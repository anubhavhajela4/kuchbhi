package bootstrap

import (
	"os"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from a local .env file when present.
// It stays silent when the file is missing so production deployments can rely on real env vars.
func LoadEnv() error {
	if _, err := os.Stat(".env"); err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return err
	}

	return godotenv.Load()
}