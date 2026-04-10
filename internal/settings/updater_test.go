// [Input] 既有 settings JSON 样例与供应商配置。
// [Output] 校验受管 env 替换、异常分支与文件兜底逻辑。
// [Pos] internal/settings 的回归测试层，保障更新规则稳定。
package settings

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"vibe-switch/internal/config"
)

func TestApplyProviderReplacesManagedKeysAndPreservesUnmanagedKeys(t *testing.T) {
	existing := []byte(`{
  "theme": "dark",
  "env": {
    "CUSTOM_FLAG": "1",
    "ANTHROPIC_API_KEY": "old",
    "ANTHROPIC_DEFAULT_SONNET_MODEL": "old-model"
  }
}`)

	providers := []config.Provider{
		{
			ID:   "glm",
			Name: "GLM",
			Env: map[string]string{
				"ANTHROPIC_API_KEY":              "glm-key",
				"ANTHROPIC_DEFAULT_HAIKU_MODEL":  "glm-4.5-air",
				"ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5-turbo",
				"ANTHROPIC_DEFAULT_OPUS_MODEL":   "glm-5.1",
			},
		},
		{
			ID:   "minimax",
			Name: "MiniMax",
			Env: map[string]string{
				"ANTHROPIC_API_KEY": "minimax-key",
			},
		},
	}

	updated, changedKeys, err := ApplyProvider(existing, providers, "glm")

	if err != nil {
		t.Fatalf("ApplyProvider() error = %v", err)
	}
	if !bytes.Contains(updated, []byte(`"CUSTOM_FLAG": "1"`)) {
		t.Fatalf("expected unmanaged env key to be preserved")
	}
	if bytes.Contains(updated, []byte(`"old-model"`)) {
		t.Fatalf("expected stale managed value to be removed")
	}
	if !reflect.DeepEqual(changedKeys, []string{
		"ANTHROPIC_API_KEY",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL",
		"ANTHROPIC_DEFAULT_OPUS_MODEL",
		"ANTHROPIC_DEFAULT_SONNET_MODEL",
	}) {
		t.Fatalf("unexpected changed keys: %v", changedKeys)
	}
}

func TestApplyProviderRejectsInvalidSettingsShape(t *testing.T) {
	_, _, err := ApplyProvider([]byte(`{"env":"invalid"}`), []config.Provider{
		{
			ID:   "glm",
			Name: "GLM",
			Env:  map[string]string{"ANTHROPIC_API_KEY": "key"},
		},
	}, "glm")
	if err == nil {
		t.Fatalf("expected invalid env shape error")
	}
}

func TestApplyProviderRejectsInvalidSettingsJSON(t *testing.T) {
	_, _, err := ApplyProvider([]byte(`{"env":`), []config.Provider{
		{
			ID:   "glm",
			Name: "GLM",
			Env:  map[string]string{"ANTHROPIC_API_KEY": "key"},
		},
	}, "glm")
	if err == nil {
		t.Fatalf("expected invalid JSON error")
	}
	if !strings.Contains(err.Error(), "failed to parse settings file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestApplyProviderRejectsUnknownProviderID(t *testing.T) {
	_, _, err := ApplyProvider([]byte(`{"env":{}}`), []config.Provider{
		{
			ID:   "glm",
			Name: "GLM",
			Env:  map[string]string{"ANTHROPIC_API_KEY": "key"},
		},
	}, "unknown-provider")
	if err == nil {
		t.Fatalf("expected unknown provider error")
	}
	if !strings.Contains(err.Error(), "failed to select provider") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEnsureSettingsFileCreatesMinimalJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	content, err := EnsureSettingsFile(path)
	if err != nil {
		t.Fatalf("EnsureSettingsFile() error = %v", err)
	}
	if string(content) != "{\n  \"env\": {}\n}\n" {
		t.Fatalf("unexpected default content: %q", string(content))
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected settings file to exist: %v", err)
	}
}
