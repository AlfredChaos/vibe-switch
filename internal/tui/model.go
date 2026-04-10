// [Input] 供应商列表、自动启动标记与 Bubble Tea 键盘事件。
// [Output] 提供可渲染的 TUI 视图与可更新的交互状态机。
// [Pos] 终端交互层，向上层暴露供应商选择结果。
package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"vibe-switch/internal/config"
)

type Model struct {
	providers  []config.Provider
	cursor     int
	autoLaunch bool
	selectedID string
}

func NewModel(providers []config.Provider, autoLaunch bool) Model {
	cloned := make([]config.Provider, len(providers))
	copy(cloned, providers)

	return Model{
		providers:  cloned,
		autoLaunch: autoLaunch,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		m.moveUp()
		return m, nil
	case "down", "j":
		m.moveDown()
		return m, nil
	case "enter":
		if len(m.providers) == 0 {
			return m, nil
		}
		m.selectedID = m.providers[m.cursor].ID
		return m, tea.Quit
	case "q", "ctrl+c":
		return m, tea.Quit
	default:
		return m, nil
	}
}

func (m Model) View() string {
	if len(m.providers) == 0 {
		return "vibe-switch\nNo providers configured.\nPress q to quit.\n"
	}

	var builder strings.Builder
	builder.WriteString("vibe-switch\n")
	builder.WriteString("Select provider with ↑/↓, confirm with Enter, quit with q.\n\n")

	for idx, provider := range m.providers {
		prefix := "  "
		if idx == m.cursor {
			prefix = "> "
		}
		builder.WriteString(fmt.Sprintf("%s%s\n", prefix, provider.Name))
	}

	builder.WriteString("\nEnv keys preview:\n")
	keys := providerEnvKeys(m.providers[m.cursor])
	for _, key := range keys {
		builder.WriteString(fmt.Sprintf("- %s\n", key))
	}

	if m.selectedID != "" {
		builder.WriteString(fmt.Sprintf("\nSelected provider: %s\n", m.selectedID))
		if m.autoLaunch {
			builder.WriteString("Auto-launch Claude: enabled\n")
		} else {
			builder.WriteString("Auto-launch Claude: disabled\n")
		}
	}

	return builder.String()
}

func (m Model) SelectedProviderID() string {
	return m.selectedID
}

func (m *Model) moveUp() {
	if len(m.providers) == 0 {
		return
	}
	if m.cursor == 0 {
		m.cursor = len(m.providers) - 1
		return
	}
	m.cursor--
}

func (m *Model) moveDown() {
	if len(m.providers) == 0 {
		return
	}
	m.cursor = (m.cursor + 1) % len(m.providers)
}

func providerEnvKeys(provider config.Provider) []string {
	keys := make([]string, 0, len(provider.Env))
	for key := range provider.Env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
