// [Input] 临时目录、配置文件路径与测试样例配置数据。
// [Output] 验证配置加载、示例生成与配置校验规则的测试结果。
// [Pos] config 包的行为回归测试，保障加载逻辑稳定。
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCreatesExampleConfigWhenMissing(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".vibe-switch", "config.json")

	cfg, created, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !created {
		t.Fatalf("expected example config to be created")
	}
	if cfg != nil {
		t.Fatalf("expected nil config when example file is generated")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read generated config: %v", err)
	}

	var parsed Config
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("example config is not valid JSON: %v", err)
	}

	glm, ok := findProviderByID(parsed.Providers, "glm")
	if !ok {
		t.Fatalf("expected glm provider in example config")
	}
	if glm.Env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] == "" {
		t.Fatalf("missing ANTHROPIC_DEFAULT_HAIKU_MODEL in glm example")
	}
	if glm.Env["ANTHROPIC_DEFAULT_SONNET_MODEL"] == "" {
		t.Fatalf("missing ANTHROPIC_DEFAULT_SONNET_MODEL in glm example")
	}
	if glm.Env["ANTHROPIC_DEFAULT_OPUS_MODEL"] == "" {
		t.Fatalf("missing ANTHROPIC_DEFAULT_OPUS_MODEL in glm example")
	}
}

func TestValidateRejectsInvalidConfigurations(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		cfg  *Config
	}{
		{
			name: "empty providers",
			cfg:  &Config{},
		},
		{
			name: "duplicate provider id",
			cfg: &Config{
				Providers: []Provider{
					{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "a"}},
					{ID: "glm", Name: "GLM Backup", Env: map[string]string{"ANTHROPIC_API_KEY": "b"}},
				},
			},
		},
		{
			name: "empty provider name",
			cfg: &Config{
				Providers: []Provider{
					{ID: "glm", Name: "", Env: map[string]string{"ANTHROPIC_API_KEY": "a"}},
				},
			},
		},
		{
			name: "empty provider env",
			cfg: &Config{
				Providers: []Provider{
					{ID: "glm", Name: "GLM", Env: map[string]string{}},
				},
			},
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := Validate(testCase.cfg); err == nil {
				t.Fatalf("Validate() expected error for case %q", testCase.name)
			}
		})
	}
}

func findProviderByID(providers []Provider, id string) (Provider, bool) {
	for _, provider := range providers {
		if provider.ID == id {
			return provider, true
		}
	}
	return Provider{}, false
}
