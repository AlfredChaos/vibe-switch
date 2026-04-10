// [Input] 用户目录、配置加载、TUI 选择器、settings 更新器与启动器依赖。
// [Output] 编排配置切换流程并返回可被入口层展示的结构化结果。
// [Pos] 应用编排层，连接 config/settings/tui/launcher 的业务流程。
package app

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"vibe-switch/internal/config"
	"vibe-switch/internal/launcher"
	"vibe-switch/internal/settings"
	"vibe-switch/internal/tui"
)

type ResultKind string

const (
	ResultCreatedExampleConfig ResultKind = "created_example_config"
	ResultCancelled            ResultKind = "cancelled"
	ResultSwitched             ResultKind = "switched"
)

type Result struct {
	Kind         ResultKind
	ConfigPath   string
	SettingsPath string
	ProviderID   string
	UpdatedKeys  []string
	AutoLaunch   bool
}

type Dependencies struct {
	HomeDir            func() (string, error)
	LoadConfig         func(path string) (*config.Config, bool, error)
	RunSelector        func(providers []config.Provider, autoLaunch bool) (string, error)
	EnsureSettingsFile func(path string) ([]byte, error)
	ApplyProvider      func(existing []byte, providers []config.Provider, providerID string) ([]byte, []string, error)
	WriteSettings      func(path string, content []byte) error
	RunClaude          func() error
}

type Runner struct {
	deps Dependencies
}

func NewRunner(deps Dependencies) Runner {
	if deps.HomeDir == nil {
		deps.HomeDir = os.UserHomeDir
	}
	if deps.LoadConfig == nil {
		deps.LoadConfig = config.Load
	}
	if deps.RunSelector == nil {
		deps.RunSelector = runSelector
	}
	if deps.EnsureSettingsFile == nil {
		deps.EnsureSettingsFile = settings.EnsureSettingsFile
	}
	if deps.ApplyProvider == nil {
		deps.ApplyProvider = settings.ApplyProvider
	}
	if deps.WriteSettings == nil {
		deps.WriteSettings = settings.WriteSettings
	}
	if deps.RunClaude == nil {
		deps.RunClaude = launcher.RunClaude
	}

	return Runner{deps: deps}
}

func (r Runner) Run() (Result, error) {
	home, err := r.deps.HomeDir()
	if err != nil {
		return Result{}, fmt.Errorf("failed to resolve home directory: %w", err)
	}

	configPath := filepath.Join(home, ".vibe-switch", "config.json")
	settingsPath := filepath.Join(home, ".claude", "settings.json")

	cfg, created, err := r.deps.LoadConfig(configPath)
	if err != nil {
		return Result{}, fmt.Errorf("failed to load config: %w", err)
	}
	if created {
		return Result{
			Kind:       ResultCreatedExampleConfig,
			ConfigPath: configPath,
		}, nil
	}
	if cfg == nil {
		return Result{}, fmt.Errorf("config is nil")
	}

	selectedProviderID, err := r.deps.RunSelector(cfg.Providers, cfg.AutoLaunchClaude)
	if err != nil {
		return Result{}, fmt.Errorf("failed to run provider selector: %w", err)
	}
	if selectedProviderID == "" {
		return Result{
			Kind:       ResultCancelled,
			ConfigPath: configPath,
		}, nil
	}

	existing, err := r.deps.EnsureSettingsFile(settingsPath)
	if err != nil {
		return Result{}, fmt.Errorf("failed to load settings file: %w", err)
	}

	updatedContent, changedKeys, err := r.deps.ApplyProvider(existing, cfg.Providers, selectedProviderID)
	if err != nil {
		return Result{}, fmt.Errorf("failed to apply provider settings: %w", err)
	}
	if err := r.deps.WriteSettings(settingsPath, updatedContent); err != nil {
		return Result{}, fmt.Errorf("failed to write settings file: %w", err)
	}

	result := Result{
		Kind:         ResultSwitched,
		ConfigPath:   configPath,
		SettingsPath: settingsPath,
		ProviderID:   selectedProviderID,
		UpdatedKeys:  changedKeys,
		AutoLaunch:   cfg.AutoLaunchClaude,
	}

	if cfg.AutoLaunchClaude {
		if err := r.deps.RunClaude(); err != nil {
			return result, fmt.Errorf("failed to launch claude: %w", err)
		}
	}

	return result, nil
}

func runSelector(providers []config.Provider, autoLaunch bool) (string, error) {
	model := tui.NewModel(providers, autoLaunch)
	program := tea.NewProgram(model)
	finalModel, err := program.Run()
	if err != nil {
		return "", err
	}

	resolvedModel, ok := finalModel.(tui.Model)
	if !ok {
		return "", fmt.Errorf("unexpected selector model type: %T", finalModel)
	}
	return resolvedModel.SelectedProviderID(), nil
}
