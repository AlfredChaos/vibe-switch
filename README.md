# vibe-switch

用途：提供一个基于 Golang 的 TUI 工具，用于切换 Claude Code 第三方供应商配置并保持 `~/.claude/settings.json` 的其他字段不变。  
架构：`cmd/` 负责 CLI 入口，`internal/` 按模块实现配置加载、TUI 选择、settings 更新与 Claude 启动。

## 目录清单

- `README.md`：根目录微架构说明与使用入口。
- `go.mod`：Go 模块与直接依赖声明。
- `go.sum`：依赖校验和（由 `go mod tidy` 生成）。
- `Makefile`：测试、构建、安装与清理命令入口。
- `cmd/`：命令入口目录。
- `internal/`：业务实现目录。
- `scripts/`：辅助构建与安装脚本。
- `docs/`：设计文档与实施计划。

## 安装与构建

> 当前沙箱环境建议显式指定缓存目录：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache`

1. 拉取依赖：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache go mod tidy`
2. 运行测试：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache make test`
3. 构建二进制：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache make build`
4. 本地运行：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache ./bin/vibe-switch`

## 全局安装与升级

1. 安装到 `~/.local/bin`：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache make install`
2. 安装后验证：`vibe-switch`
3. 重新构建并覆盖安装：`GOCACHE=/tmp/vibe-gocache GOMODCACHE=/tmp/vibe-gomodcache make reinstall`
4. 卸载命令：`make uninstall`

如果你想手工指定安装目录，也可以直接执行：

```bash
INSTALL_DIR="$HOME/.local/bin" ./scripts/install.sh
```

## 配置文件位置

- `~/.vibe-switch/config.json`：`vibe-switch` 的供应商配置文件；首次运行若不存在会自动生成示例并退出。
- `~/.claude/settings.json`：Claude Code 配置文件；工具只更新顶层 `env` 中的受管键，不覆盖其他配置。

## 使用流程

1. 执行 `vibe-switch`（或 `go run ./cmd/vibe-switch`）。
2. 若是首次运行，程序会创建 `~/.vibe-switch/config.json` 并提示你填写密钥。
3. 在 TUI 中使用 `↑/↓` 选择供应商，按 `Enter` 确认，`q` 或 `Ctrl+C` 取消。
4. 确认后程序会更新 `~/.claude/settings.json` 的 `env` 受管键并输出变更结果。
5. 当 `auto_launch_claude` 为 `true` 时，切换成功后会执行 `claude --dangerously-skip-permissions`。

## `env` 更新策略

- 受管键集合 = `config.json` 中所有供应商 `env` 键的并集。
- 切换时先删除旧供应商受管键，再写入当前供应商 `env`。
- 非受管 `env` 键保持不变（例如你手动维护的其他环境变量）。

## 示例配置

```json
{
  "version": 1,
  "auto_launch_claude": false,
  "providers": [
    {
      "id": "glm",
      "name": "GLM",
      "env": {
        "ANTHROPIC_BASE_URL": "https://open.bigmodel.cn/api/anthropic",
        "ANTHROPIC_API_KEY": "replace-with-glm-api-key",
        "ANTHROPIC_DEFAULT_HAIKU_MODEL": "glm-4.5-air",
        "ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5-turbo",
        "ANTHROPIC_DEFAULT_OPUS_MODEL": "glm-5.1"
      }
    },
    {
      "id": "minimax",
      "name": "MiniMax",
      "env": {
        "ANTHROPIC_BASE_URL": "https://api.minimax.chat/anthropic",
        "ANTHROPIC_API_KEY": "replace-with-minimax-api-key"
      }
    }
  ]
}
```
