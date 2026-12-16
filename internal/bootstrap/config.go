package bootstrap

import (
	"encoding/json"
	"errors"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	ConfigYaml ConfigYaml
	Sentences  PackageMemory
}

type ConfigYaml struct {
	FirstMesage       string `yaml:"first_message"`
	BIO               string `yaml:"bio"`
	MaxLenContext     int    `yaml:"max_len_context"`
	MaxLenMemoryInput int    `yaml:"max_len_memory_input"`
}

type PackageMemory struct {
	Sentences []string `json:"sentences"`
}

const (
	pathConfig        = "config.yaml"
	pathPackageMemory = "package_memory.json"
)

func Loadcfg() (*Config, error) {
	cfgYaml, err := file[ConfigYaml](pathConfig, yaml.Unmarshal)
	if err != nil {
		return nil, err
	}

	if len(cfgYaml.BIO) > 400 {
		return nil, errors.New("len bio exceeds 400 tokens")
	}

	cfgPackageMemory, err := file[PackageMemory](pathPackageMemory, json.Unmarshal)
	if err != nil {
		return nil, err
	}

	return &Config{
		ConfigYaml: cfgYaml,
		Sentences:  cfgPackageMemory,
	}, nil
}

func file[T any](path string, unmarshal func(data []byte, v any) error) (T, error) {
	var output T

	p, err := findeFile(path)
	if err != nil {
		return output, err
	}

	data, err := os.ReadFile(p)
	if err != nil {
		return output, err
	}

	if err := unmarshal(data, &output); err != nil {
		return output, err
	}

	return output, nil
}
