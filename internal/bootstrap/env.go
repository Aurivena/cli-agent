package bootstrap

import (
	"cli-agent/internal/tools"
	"errors"
	"os"

	"charm.land/log/v2"
	"github.com/joho/godotenv"
)

type Env struct {
	ApiKey string `env:"API_KEY"`
}

const (
	pathEnv = ".env"
)

func Loadenv() (*Env, error) {
	if apiKey := os.Getenv("API_KEY"); apiKey != "" {
		return &Env{ApiKey: apiKey}, nil
	}

	path, err := tools.FindeFile(pathEnv)
	if err != nil {
		return nil, err
	}

	if err := godotenv.Load(path); err != nil {
		return nil, err
	}

	out := &Env{
		ApiKey: os.Getenv("API_KEY"),
	}

	if out.ApiKey == "" {
		log.Error("ENV is nil")
		return nil, errors.New("ENV is nil")
	}

	return out, nil
}
