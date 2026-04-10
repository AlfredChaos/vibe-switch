# Vibe Switch 设计文档

日期：`2026-04-10`

## 目标

开发一个基于 Golang 的 TUI 工具 `vibe-switch`，用于在 `~/.claude/settings.json` 中一键切换第三方供应商配置。工具只更新 `env` 字段，不覆盖其他设置；当 `~/.vibe-switch/config.json` 的全局开关开启时，切换完成后自动执行 `claude --dangerously-skip-permissions`。

## 背景与约束

- 目标配置文件固定为 `~/.claude/settings.json`。
- 工具配置文件固定为 `~/.vibe-switch/config.json`。
- 配置采用单文件 JSON，不拆分多文件。
- 切换供应商时，清理由 `vibe-switch` 管理的旧供应商键，仅保留当前供应商声明的受管键。
- `settings.json.env` 中其他非供应商环境变量必须保留。
- 若 `~/.vibe-switch/config.json` 不存在，则自动生成示例配置并提示用户编辑。
- 自动启动 Claude 为顶层全局开关，而不是逐供应商配置。
- 供应商模型字段不做硬编码，统一视为 `env` 的任意键值对，需支持 GLM 这类按 Haiku / Sonnet / Opus 分别声明模型的场景。

## 推荐方案

采用 **单二进制 + Bubble Tea TUI + 单文件 JSON 配置**：

- 使用 Bubble Tea 实现方向键选择、回车确认、退出提示等终端交互。
- 使用分层结构隔离配置加载、`settings.json` 更新、Claude 启动与 TUI 状态机。
- 首版仅提供交互式入口，但内部实现保留后续扩展非交互命令的空间。

## 配置结构

`~/.vibe-switch/config.json`：

```json
{
  "version": 1,
  "auto_launch_claude": true,
  "providers": [
    {
      "id": "glm",
      "name": "GLM",
      "env": {
        "ANTHROPIC_BASE_URL": "https://...",
        "ANTHROPIC_API_KEY": "your-key",
        "ANTHROPIC_DEFAULT_HAIKU_MODEL": "glm-4.5-air",
        "ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5-turbo",
        "ANTHROPIC_DEFAULT_OPUS_MODEL": "glm-5.1"
      }
    },
    {
      "id": "minimax",
      "name": "MiniMax",
      "env": {
        "ANTHROPIC_BASE_URL": "https://...",
        "ANTHROPIC_API_KEY": "your-key"
      }
    }
  ]
}
```

字段说明：

- `version`：为未来配置升级保留版本位。
- `auto_launch_claude`：切换成功后是否自动启动 Claude。
- `providers[].id`：内部稳定标识。
- `providers[].name`：TUI 显示名称。
- `providers[].env`：该供应商声明的所有环境变量；API Key、Base URL、模型分档字段均统一放入此对象。

## 数据流与更新算法

### 启动流程

1. 启动 `vibe-switch`。
2. 检查 `~/.vibe-switch/config.json`：
   - 不存在：创建示例配置，提示用户编辑后退出。
   - 存在：加载并校验配置。
3. 渲染供应商列表 TUI。
4. 用户使用方向键选择供应商，按 `Enter` 确认。
5. 读取并更新 `~/.claude/settings.json`。
6. 若配置开启 `auto_launch_claude`，则启动 `claude --dangerously-skip-permissions`。

### `settings.json` 更新规则

1. 读取 `~/.claude/settings.json`：
   - 不存在：以最小结构 `{ "env": {} }` 初始化。
   - JSON 非法：报错退出，避免误覆盖。
2. 确保顶层 `env` 存在且为对象，否则报错退出。
3. 遍历 `config.json` 中所有 `providers[*].env` 的键，构建“受管键集合”。
4. 从现有 `settings.json.env` 中删除所有受管键。
5. 将当前选中供应商的 `env` 合并到 `settings.json.env`。
6. 以格式化 JSON 回写原文件。

该算法满足以下目标：

- 旧供应商受管键被清理。
- 当前供应商声明的键完整写入。
- 非供应商环境变量原样保留。
- 支持 `ANTHROPIC_DEFAULT_HAIKU_MODEL`、`ANTHROPIC_DEFAULT_SONNET_MODEL`、`ANTHROPIC_DEFAULT_OPUS_MODEL` 等分档模型键，无需额外分支。

## 模块划分

- `cmd/vibe-switch/main.go`
  - 程序入口，组装依赖并启动 TUI。
- `internal/config/config.go`
  - 配置结构、加载、校验、示例配置生成。
- `internal/settings/updater.go`
  - 读取、合并并回写 `~/.claude/settings.json`。
- `internal/launcher/claude.go`
  - 负责执行 `claude --dangerously-skip-permissions`。
- `internal/tui/model.go`
  - Bubble Tea 状态机、键盘交互、结果展示。

## TUI 交互设计

- 键位：
  - `↑ / ↓`：切换供应商
  - `Enter`：确认切换
  - `q` / `Ctrl+C`：退出
- 展示信息：
  - 标题与简短说明
  - 供应商列表
  - 当前选中项的 `env` 键预览（只显示键名，不显示敏感值）
  - 底部键位提示
- 成功态：
  - 显示当前已切换供应商
  - 显示更新的键名
  - 显示是否自动启动 Claude

## 错误处理

- 配置文件不存在：自动生成示例配置并退出。
- 配置 JSON 非法：报错退出，不改动任何目标文件。
- `providers` 为空、`id` 重复、缺少 `name`、缺少 `env`：报错退出。
- `settings.json` 非法或 `env` 非对象：报错退出。
- 写文件失败：报错退出。
- Claude 未安装或执行失败：保留已切换结果，仅提示启动失败。

所有日志与错误消息保持英文，便于检索。

## 测试策略

优先对核心逻辑做 TDD：

- 生成示例配置文件。
- 配置文件加载与校验。
- 受管键集合计算。
- 清理旧供应商键并保留非受管键。
- 写入 GLM 多模型字段。
- `settings.json` 缺失时自动初始化。
- `settings.json` 非法时拒绝写入。
- TUI 状态机基础行为（上下移动、确认、退出）。

## 后续扩展点

- 增加非交互命令，如 `vibe-switch use glm`。
- 在 TUI 中展示当前已激活供应商。
- 支持在配置中自定义 Claude 启动命令。
- 支持导入/导出模板配置。
