# internal/app

用途：编排 `vibe-switch` 的主流程，连接配置加载、TUI 选择、settings 写回与 Claude 启动。  
约束：当用户未确认选择时不得写入 settings；示例配置创建与切换成功需返回结构化结果。

## 文件清单

- `app.go`：定义 `Runner`、`Dependencies`、`Result`，串联 `config/tui/settings/launcher`。
- `app_test.go`：覆盖示例配置创建、取消选择不写入、成功切换、启动失败但写入已完成等场景。
