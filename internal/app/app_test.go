// [Input] 依赖注入桩、临时目录路径与供应商配置样例。
// [Output] 校验应用编排层在创建配置、取消选择、写入 settings 与自动启动时的行为。
// [Pos] internal/app 回归测试层，保障入口编排逻辑稳定。
package app

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"vibe-switch/internal/config"
)

func TestRunCreatesExampleConfigAndReturnsResult(t *testing.T) {
	home := t.TempDir()

	runner := NewRunner(Dependencies{
		HomeDir: func() (string, error) { return home, nil },
		LoadConfig: func(path string) (*config.Config, bool, error) {
			expected := filepath.Join(home, ".vibe-switch", "config.json")
			if path != expected {
				t.Fatalf("config path = %q, want %q", path, expected)
			}
			return nil, true, nil
		},
	})

	result, err := runner.Run()
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Kind != ResultCreatedExampleConfig {
		t.Fatalf("result kind = %q, want %q", result.Kind, ResultCreatedExampleConfig)
	}
	if result.ConfigPath == "" {
		t.Fatalf("config path should not be empty")
	}
}

func TestRunCancelledSelectionDoesNotTouchSettings(t *testing.T) {
	cfg := &config.Config{
		AutoLaunchClaude: false,
		Providers: []config.Provider{
			{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "k"}},
		},
	}

	runner := NewRunner(Dependencies{
		HomeDir:    func() (string, error) { return "/tmp/home", nil },
		LoadConfig: func(string) (*config.Config, bool, error) { return cfg, false, nil },
		RunSelector: func([]config.Provider, bool) (string, error) {
			return "", nil
		},
		EnsureSettingsFile: func(string) ([]byte, error) {
			t.Fatalf("EnsureSettingsFile should not be called when selection cancelled")
			return nil, nil
		},
	})

	result, err := runner.Run()
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Kind != ResultCancelled {
		t.Fatalf("result kind = %q, want %q", result.Kind, ResultCancelled)
	}
}

func TestRunUpdatesSettingsAndAutoLaunchesClaude(t *testing.T) {
	home := t.TempDir()
	cfg := &config.Config{
		AutoLaunchClaude: true,
		Providers: []config.Provider{
			{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "new-key"}},
		},
	}

	var wrotePath string
	var wroteContent []byte
	launchCalled := false

	runner := NewRunner(Dependencies{
		HomeDir:    func() (string, error) { return home, nil },
		LoadConfig: func(string) (*config.Config, bool, error) { return cfg, false, nil },
		RunSelector: func(providers []config.Provider, autoLaunch bool) (string, error) {
			if !autoLaunch {
				t.Fatalf("autoLaunch = false, want true")
			}
			if len(providers) != 1 || providers[0].ID != "glm" {
				t.Fatalf("unexpected providers: %#v", providers)
			}
			return "glm", nil
		},
		EnsureSettingsFile: func(path string) ([]byte, error) {
			expected := filepath.Join(home, ".claude", "settings.json")
			if path != expected {
				t.Fatalf("settings path = %q, want %q", path, expected)
			}
			return []byte("{\n  \"env\": {}\n}\n"), nil
		},
		ApplyProvider: func(existing []byte, providers []config.Provider, providerID string) ([]byte, []string, error) {
			if providerID != "glm" {
				t.Fatalf("providerID = %q, want %q", providerID, "glm")
			}
			return []byte("{\n  \"env\": {\n    \"ANTHROPIC_API_KEY\": \"new-key\"\n  }\n}\n"), []string{"ANTHROPIC_API_KEY"}, nil
		},
		WriteSettings: func(path string, content []byte) error {
			wrotePath = path
			wroteContent = append([]byte(nil), content...)
			return nil
		},
		RunClaude: func() error {
			launchCalled = true
			return nil
		},
	})

	result, err := runner.Run()
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Kind != ResultSwitched {
		t.Fatalf("result kind = %q, want %q", result.Kind, ResultSwitched)
	}
	if !result.AutoLaunch {
		t.Fatalf("result auto launch = false, want true")
	}
	if !reflect.DeepEqual(result.UpdatedKeys, []string{"ANTHROPIC_API_KEY"}) {
		t.Fatalf("updated keys = %v", result.UpdatedKeys)
	}
	if wrotePath == "" || len(wroteContent) == 0 {
		t.Fatalf("expected settings file to be written")
	}
	if !launchCalled {
		t.Fatalf("expected claude launcher to be called")
	}
}

func TestRunReturnsLauncherErrorAfterWritingSettings(t *testing.T) {
	cfg := &config.Config{
		AutoLaunchClaude: true,
		Providers: []config.Provider{
			{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "new-key"}},
		},
	}

	wrote := false
	runner := NewRunner(Dependencies{
		HomeDir:            func() (string, error) { return "/tmp/home", nil },
		LoadConfig:         func(string) (*config.Config, bool, error) { return cfg, false, nil },
		RunSelector:        func([]config.Provider, bool) (string, error) { return "glm", nil },
		EnsureSettingsFile: func(string) ([]byte, error) { return []byte("{\"env\":{}}"), nil },
		ApplyProvider: func([]byte, []config.Provider, string) ([]byte, []string, error) {
			return []byte("{\"env\":{\"ANTHROPIC_API_KEY\":\"k\"}}"), []string{"ANTHROPIC_API_KEY"}, nil
		},
		WriteSettings: func(string, []byte) error { wrote = true; return nil },
		RunClaude:     func() error { return errors.New("launch failed") },
	})

	_, err := runner.Run()
	if err == nil {
		t.Fatalf("expected launcher error")
	}
	if !wrote {
		t.Fatalf("expected settings to be written before launcher failure")
	}
}
