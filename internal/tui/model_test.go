// [Input] 供应商配置样例与用户键盘事件消息。
// [Output] 校验 TUI 状态机选择、确认与退出行为。
// [Pos] internal/tui 回归测试层，保障交互行为稳定。
package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"vibe-switch/internal/config"
)

func TestModelMovesSelectionDownAndConfirmsProvider(t *testing.T) {
	providers := []config.Provider{
		{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "secret-glm"}},
		{ID: "minimax", Name: "MiniMax", Env: map[string]string{"ANTHROPIC_API_KEY": "secret-mini"}},
	}

	model := NewModel(providers, false)
	if model.SelectedProviderID() != "" {
		t.Fatalf("selected provider should be empty before confirm")
	}
	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	next, cmd := next.(Model).Update(tea.KeyMsg{Type: tea.KeyEnter})

	updated := next.(Model)
	if updated.SelectedProviderID() != "minimax" {
		t.Fatalf("selected provider = %q, want %q", updated.SelectedProviderID(), "minimax")
	}
	if cmd == nil {
		t.Fatalf("expected quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected quit message after confirm")
	}
}

func TestModelCyclesSelectionByKeyUpThenConfirms(t *testing.T) {
	providers := []config.Provider{
		{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "secret-glm"}},
		{ID: "minimax", Name: "MiniMax", Env: map[string]string{"ANTHROPIC_API_KEY": "secret-mini"}},
	}

	model := NewModel(providers, false)
	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyUp})
	next, cmd := next.(Model).Update(tea.KeyMsg{Type: tea.KeyEnter})

	updated := next.(Model)
	if updated.SelectedProviderID() != "minimax" {
		t.Fatalf("selected provider = %q, want %q", updated.SelectedProviderID(), "minimax")
	}
	if cmd == nil {
		t.Fatalf("expected quit command")
	}
}

func TestModelQuitByQ(t *testing.T) {
	providers := []config.Provider{
		{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "secret"}},
	}

	model := NewModel(providers, false)
	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatalf("expected quit command when pressing q")
	}
}

func TestModelQuitByCtrlC(t *testing.T) {
	providers := []config.Provider{
		{ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "secret"}},
	}

	model := NewModel(providers, false)
	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatalf("expected quit command when pressing ctrl+c")
	}
}

func TestViewOnlyShowsEnvKeysNotValues(t *testing.T) {
	providers := []config.Provider{
		{
			ID:   "glm",
			Name: "GLM",
			Env: map[string]string{
				"ANTHROPIC_API_KEY":              "secret-key",
				"ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5-turbo",
			},
		},
	}

	model := NewModel(providers, false)
	view := model.View()
	if !strings.Contains(view, "ANTHROPIC_API_KEY") {
		t.Fatalf("expected env key in preview")
	}
	if strings.Contains(view, "secret-key") {
		t.Fatalf("preview should not contain env value")
	}
}
