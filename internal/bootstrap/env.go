package bootstrap

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Env struct {
	ApiKey  string `env:"API_KEY"`
	ModelAI string `env:"MODEL_AI"`
	BaseURL string `env:"BASE_URL"`
}

func Loadenv() (*Env, error) {
	path, err := findenv()
	if err != nil {
		return nil, err
	}

	if err := godotenv.Load(path); err != nil {
		return nil, err
	}

	return &Env{
		ApiKey:  os.Getenv("API_KEY"),
		ModelAI: os.Getenv("MODEL_AI"),
		BaseURL: os.Getenv("BASE_URL"),
	}, nil
}

func findenv() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New(".env not found")
		}

		dir = parent
	}
}
