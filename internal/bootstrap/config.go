package bootstrap

import (
	"cli-agent/internal/tools"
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
	Setting Setting `yaml:"setting"`
	AI      AI      `yaml:"ai"`
}
type Setting struct {
	MessageAI               string `yaml:"message_ai"`
	BIO                     string `yaml:"bio"`
	MaxLenMessagesInHistory int    `yaml:"max_len_messages_in_history"`
}

type AI struct {
	ModelAI           string  `yaml:"model_ai"`
	URL               string  `yaml:"url"`
	Temperature       float64 `yaml:"temperature"`
	TopP              float64 `yaml:"topP"`
	MaxTokens         int     `yaml:"maxTokens"`
	ReasoningEffort   string  `yaml:"reasoning_effort"`
	Seed              int     `yaml:"seed"`
	Stream            bool    `yaml:"stream"`
	ParallelToolCalls bool    `yaml:"parallel_tool_calls"`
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

	if len(cfgYaml.Setting.BIO) > 400 {
		return nil, errors.New("len bio exceeds 400 tokens")
	}

	cfgPackageMemory, err := file[PackageMemory](pathPackageMemory, json.Unmarshal)
	if err != nil {
		return nil, err
	}

	if cfgYaml.AI.ModelAI == "" || cfgYaml.AI.URL == "" {
		return nil, errors.New("CFG is NOT VALID. Rechck pls")
	}

	return &Config{
		ConfigYaml: cfgYaml,
		Sentences:  cfgPackageMemory,
	}, nil
}

func file[T any](path string, unmarshal func(data []byte, v any) error) (T, error) {
	var output T

	p, err := tools.FindeFile(path)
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
