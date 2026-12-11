package bootstrap

import (
	"os"

	"github.com/joho/godotenv"
)

type Env struct {
	ApiKey  string `env:"API_KEY"`
	ModelAI string `env:"MODEL_AI"`
	BaseURL string `env:"BASE_URL"`
}

const (
	pathEnv = ".env"
)

func Loadenv() (*Env, error) {
	path, err := findeFile(pathEnv)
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
