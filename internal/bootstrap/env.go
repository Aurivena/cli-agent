package bootstrap

import (
	"cli-agent/internal/tools"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Env struct {
	ApiKey string `env:"API_KEY"`
}

const (
	pathEnv = ".env"
)

func Loadenv(required bool) (*Env, error) {
	key := strings.TrimSpace(os.Getenv("API_KEY"))
	if key == "" {
		path, err := tools.FindeFile(pathEnv)
		switch {
		case err == nil:
			values, err := godotenv.Read(path)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", path, err)
			}
			key = strings.TrimSpace(values["API_KEY"])
		case !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
	}
	if required && key == "" {
		return nil, errors.New("API_KEY is required for a remote endpoint")
	}
	return &Env{ApiKey: key}, nil
}
