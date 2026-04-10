// [Input] 配置文件路径与磁盘中的 JSON 配置内容。
// [Output] 提供配置加载、示例生成与合法性校验能力。
// [Pos] 应用配置层，向上游模块暴露统一配置模型与读取入口。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Version          int        `json:"version"`
	AutoLaunchClaude bool       `json:"auto_launch_claude"`
	Providers        []Provider `json:"providers"`
}

type Provider struct {
	ID   string            `json:"id"`
	Name string            `json:"name"`
	Env  map[string]string `json:"env"`
}

func Load(path string) (*Config, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errorsIsNotExist(err) {
			if err := writeExampleConfig(path); err != nil {
				return nil, false, err
			}
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, false, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := Validate(&cfg); err != nil {
		return nil, false, err
	}

	return &cfg, false, nil
}

func Validate(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config must not be nil")
	}

	if len(cfg.Providers) == 0 {
		return fmt.Errorf("providers must not be empty")
	}

	seenIDs := make(map[string]struct{}, len(cfg.Providers))
	for _, provider := range cfg.Providers {
		id := strings.TrimSpace(provider.ID)
		if id == "" {
			return fmt.Errorf("provider id must not be empty")
		}
		if _, exists := seenIDs[id]; exists {
			return fmt.Errorf("duplicate provider id: %s", id)
		}
		seenIDs[id] = struct{}{}

		if strings.TrimSpace(provider.Name) == "" {
			return fmt.Errorf("provider name must not be empty: %s", id)
		}
		if len(provider.Env) == 0 {
			return fmt.Errorf("provider env must not be empty: %s", id)
		}

		for key := range provider.Env {
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("provider env key must not be empty: %s", id)
			}
		}
	}

	return nil
}

func Example() Config {
	return Config{
		Version:          1,
		AutoLaunchClaude: false,
		Providers: []Provider{
			{
				ID:   "glm",
				Name: "GLM",
				Env: map[string]string{
					"ANTHROPIC_BASE_URL":             "https://open.bigmodel.cn/api/anthropic",
					"ANTHROPIC_API_KEY":              "replace-with-glm-api-key",
					"ANTHROPIC_DEFAULT_HAIKU_MODEL":  "glm-4.5-air",
					"ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5-turbo",
					"ANTHROPIC_DEFAULT_OPUS_MODEL":   "glm-5.1",
				},
			},
			{
				ID:   "minimax",
				Name: "MiniMax",
				Env: map[string]string{
					"ANTHROPIC_BASE_URL": "https://api.minimax.chat/anthropic",
					"ANTHROPIC_API_KEY":  "replace-with-minimax-api-key",
				},
			},
		},
	}
}

func writeExampleConfig(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	content, err := json.MarshalIndent(Example(), "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal example config: %w", err)
	}
	content = append(content, '\n')

	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("failed to write example config file: %w", err)
	}

	return nil
}

func errorsIsNotExist(err error) bool {
	return os.IsNotExist(err)
}
