package config

import (
	"errors"
	"os"
)

func DatabaseURL() (string, error) {
	url := os.Getenv("RGS_DATABASE_URL")
	if url == "" {
		return "", errors.New("RGS_DATABASE_URL is required")
	}
	return url, nil
}
