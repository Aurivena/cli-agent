package bootstrap

import (
	"errors"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	FirstMesage   string `yaml:"first_message"`
	BIO           string `yaml:"bio"`
	MaxLenContext int    `yaml:"max_len_context"`
}

const (
	pathConfig = "config.yaml"
)

func Loadecfg() (*Config, error) {
	path, err := findeFile(pathConfig)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if len(cfg.BIO) > 400 {
		return nil, errors.New("len bio exceeds 400 tokens")
	}

	return &cfg, nil
}
