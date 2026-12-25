package bootstrap

import (
	"cli-agent/internal/tools"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	RequireAPIKey bool
	ConfigYaml    ConfigYaml
	Sentences     PackageMemory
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
		return nil, errors.New("setting.bio exceeds 400 bytes")
	}

	limit := cfgYaml.Setting.MaxLenMessagesInHistory
	if limit < -1 || limit == 1 {
		return nil, errors.New("setting.max_len_messages_in_history must be -1, 0 or at least 2")
	}
	cfgYaml.AI.ModelAI = strings.TrimSpace(cfgYaml.AI.ModelAI)
	if cfgYaml.AI.ModelAI == "" {
		return nil, errors.New("ai.model_ai is required")
	}
	endpoint, err := url.Parse(cfgYaml.AI.URL)
	if err != nil || (endpoint.Scheme != "https" && endpoint.Scheme != "http") || endpoint.Hostname() == "" || strings.HasSuffix(endpoint.Host, ":") {
		return nil, errors.New("ai.url must be an absolute HTTP or HTTPS URL with a host")
	}
	if port := endpoint.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return nil, errors.New("ai.url port must be between 1 and 65535")
		}
	}
	host := endpoint.Hostname()
	local := strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()

	cfgPackageMemory, err := file[PackageMemory](pathPackageMemory, json.Unmarshal)
	if err != nil {
		return nil, err
	}

	return &Config{
		RequireAPIKey: !local,
		ConfigYaml:    cfgYaml,
		Sentences:     cfgPackageMemory,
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
		return output, fmt.Errorf("parse %s: %w", p, err)
	}

	return output, nil
}
