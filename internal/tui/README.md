# internal/tui

用途：提供供应商选择 TUI 状态机，处理方向键、确认与退出交互。  
约束：预览区仅显示 `env` 键名，不显示敏感值。

## 文件清单

- `model.go`：实现 `NewModel/Init/Update/View/SelectedProviderID`，支持 `↑/↓`、`Enter`、`q`、`Ctrl+C`。
- `model_test.go`：覆盖选择确认、上移循环、`q` 与 `Ctrl+C` 退出、键名预览不泄露值。
