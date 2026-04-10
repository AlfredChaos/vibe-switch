# internal

用途：承载应用内部实现模块，按“配置 → 交互选择 → 文件更新 → 启动命令”拆分职责。  
约束：子目录模块保持高内聚低耦合，通过 `internal/app` 完成统一编排。

## 子目录清单

- `app/`：主流程编排层，连接配置加载、TUI、settings 更新与 Claude 启动。
- `config/`：读取并校验 `~/.vibe-switch/config.json`，支持首次示例配置生成。
- `settings/`：更新 `~/.claude/settings.json` 的受管 `env` 键并保留非受管键。
- `tui/`：Bubble Tea 交互模型，提供供应商选择与键名预览。
- `launcher/`：封装 `claude --dangerously-skip-permissions` 启动命令。
