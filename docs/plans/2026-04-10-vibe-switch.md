# Vibe Switch Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 构建一个基于 Go 的 `vibe-switch` TUI 工具，在不覆盖其他配置的前提下切换 `~/.claude/settings.json` 中的受管 `env` 键，并可按配置自动启动 Claude。

**Architecture:** 采用分层结构：`config` 负责配置加载与示例文件生成，`settings` 负责合并并回写 Claude 配置，`launcher` 负责启动 Claude，`tui` 负责 Bubble Tea 交互，`cmd` 负责装配与启动。受管键通过所有供应商 `env` 键的并集计算，从而既能清理旧供应商键，又能保留非受管环境变量。

**Tech Stack:** Go 1.23+、Bubble Tea、Bubbles、Lip Gloss、标准库 `encoding/json` / `os` / `os/exec`、`testing`

---

### Task 1: 初始化模块与依赖

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `cmd/vibe-switch/main.go`
- Create: `README.md`

**Step 1: 写失败测试前先初始化模块骨架**

创建 `go.mod`，模块名使用 `vibe-switch`，加入 Bubble Tea 相关依赖；在 `cmd/vibe-switch/main.go` 中仅保留一个最小 `main()` 占位实现。

**Step 2: 运行格式与依赖拉取**

Run: `go mod tidy`
Expected: 下载依赖成功并生成 `go.sum`

**Step 3: 写最小入口实现**

在 `cmd/vibe-switch/main.go` 中补齐最小入口，先返回可编译的空程序，后续任务再注入真实依赖。

**Step 4: 运行构建验证**

Run: `go build ./...`
Expected: PASS

**Step 5: Commit**

```bash
git add go.mod go.sum cmd/vibe-switch/main.go README.md
git commit -m "chore(cli): bootstrap go module"
```

### Task 2: 为配置加载写失败测试

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`
- Modify: `cmd/vibe-switch/main.go`

**Step 1: Write the failing test**

在 `internal/config/config_test.go` 中写以下测试：

```go
func TestLoadCreatesExampleConfigWhenMissing(t *testing.T) {
    home := t.TempDir()
    path := filepath.Join(home, ".vibe-switch", "config.json")

    cfg, created, err := Load(path)

    if err != nil {
        t.Fatalf("Load() error = %v", err)
    }
    if !created {
        t.Fatalf("expected example config to be created")
    }
    if cfg != nil {
        t.Fatalf("expected nil config when example file is generated")
    }
    if _, err := os.Stat(path); err != nil {
        t.Fatalf("expected example config file: %v", err)
    }
}
```

再补一个校验失败测试，验证重复 `id` 或空 `providers` 会报错。

**Step 2: Run test to verify it fails**

Run: `go test ./internal/config -run TestLoadCreatesExampleConfigWhenMissing -v`
Expected: FAIL with `undefined: Load`

**Step 3: Write minimal implementation**

在 `internal/config/config.go` 中定义：

- `type Config`
- `type Provider`
- `func Load(path string) (*Config, bool, error)`
- `func Validate(cfg *Config) error`
- `func Example() Config`

要求：

- 文件不存在时自动创建父目录与示例配置文件。
- 创建示例配置后返回 `(*Config)(nil), true, nil`。
- 非法配置返回英文错误。

**Step 4: Run test to verify it passes**

Run: `go test ./internal/config -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/config/config.go internal/config/config_test.go cmd/vibe-switch/main.go
git commit -m "feat(config): load and validate provider config"
```

### Task 3: 为受管键合并逻辑写失败测试

**Files:**
- Create: `internal/settings/updater.go`
- Create: `internal/settings/updater_test.go`
- Modify: `internal/config/config.go`

**Step 1: Write the failing test**

在 `internal/settings/updater_test.go` 中先写一个保留非受管键的测试：

```go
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
            ID: "glm",
            Name: "GLM",
            Env: map[string]string{
                "ANTHROPIC_API_KEY": "glm-key",
                "ANTHROPIC_DEFAULT_HAIKU_MODEL": "glm-4.5-air",
                "ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5-turbo",
                "ANTHROPIC_DEFAULT_OPUS_MODEL": "glm-5.1",
            },
        },
        {
            ID: "minimax",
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
    if !reflect.DeepEqual(changedKeys, []string{
        "ANTHROPIC_API_KEY",
        "ANTHROPIC_DEFAULT_HAIKU_MODEL",
        "ANTHROPIC_DEFAULT_OPUS_MODEL",
        "ANTHROPIC_DEFAULT_SONNET_MODEL",
    }) {
        t.Fatalf("unexpected changed keys: %v", changedKeys)
    }
}
```

再补一个测试，验证非法 `settings.json` 或 `env` 非对象时返回错误。

**Step 2: Run test to verify it fails**

Run: `go test ./internal/settings -run TestApplyProviderReplacesManagedKeysAndPreservesUnmanagedKeys -v`
Expected: FAIL with `undefined: ApplyProvider`

**Step 3: Write minimal implementation**

在 `internal/settings/updater.go` 中实现：

- `func ApplyProvider(existing []byte, providers []config.Provider, providerID string) ([]byte, []string, error)`
- `func ManagedKeys(providers []config.Provider) []string`
- `func EnsureSettingsFile(path string) ([]byte, error)`
- `func WriteSettings(path string, content []byte) error`

要求：

- 不存在时返回最小 JSON：`{"env":{}}`
- 仅操作顶层 `env`
- 所有错误信息使用英文
- 输出格式化 JSON，便于人工查看

**Step 4: Run test to verify it passes**

Run: `go test ./internal/settings -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/settings/updater.go internal/settings/updater_test.go internal/config/config.go
git commit -m "feat(settings): apply managed env updates safely"
```

### Task 4: 为 Claude 启动器写失败测试

**Files:**
- Create: `internal/launcher/claude.go`
- Create: `internal/launcher/claude_test.go`

**Step 1: Write the failing test**

在 `internal/launcher/claude_test.go` 中写一个命令构造测试：

```go
func TestBuildClaudeCommand(t *testing.T) {
    cmd := BuildClaudeCommand()

    if got, want := cmd.Path, "claude"; !strings.Contains(got, want) && filepath.Base(got) != want {
        t.Fatalf("command path = %q, want contains %q", got, want)
    }
    if !reflect.DeepEqual(cmd.Args, []string{"claude", "--dangerously-skip-permissions"}) {
        t.Fatalf("args = %v", cmd.Args)
    }
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/launcher -run TestBuildClaudeCommand -v`
Expected: FAIL with `undefined: BuildClaudeCommand`

**Step 3: Write minimal implementation**

在 `internal/launcher/claude.go` 中实现：

- `func BuildClaudeCommand() *exec.Cmd`
- `func RunClaude() error`

要求：

- `RunClaude()` 透传 `stdin/stdout/stderr`
- 命令失败时返回英文错误

**Step 4: Run test to verify it passes**

Run: `go test ./internal/launcher -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/launcher/claude.go internal/launcher/claude_test.go
git commit -m "feat(launcher): add claude command launcher"
```

### Task 5: 为 TUI 状态机写失败测试

**Files:**
- Create: `internal/tui/model.go`
- Create: `internal/tui/model_test.go`
- Modify: `internal/config/config.go`

**Step 1: Write the failing test**

在 `internal/tui/model_test.go` 中写 Bubble Tea 模型行为测试：

```go
func TestModelMovesSelectionDownAndConfirmsProvider(t *testing.T) {
    providers := []config.Provider{
        {ID: "glm", Name: "GLM", Env: map[string]string{"ANTHROPIC_API_KEY": "1"}},
        {ID: "minimax", Name: "MiniMax", Env: map[string]string{"ANTHROPIC_API_KEY": "2"}},
    }

    model := NewModel(providers, false)
    updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
    updated, cmd := updated.(Model).Update(tea.KeyMsg{Type: tea.KeyEnter})

    next := updated.(Model)
    if next.SelectedProviderID() != "minimax" {
        t.Fatalf("selected provider = %q", next.SelectedProviderID())
    }
    if cmd == nil {
        t.Fatalf("expected confirm command")
    }
}
```

再补一个测试验证 `q` 会退出。

**Step 2: Run test to verify it fails**

Run: `go test ./internal/tui -run TestModelMovesSelectionDownAndConfirmsProvider -v`
Expected: FAIL with `undefined: NewModel`

**Step 3: Write minimal implementation**

在 `internal/tui/model.go` 中实现：

- `type Model`
- `func NewModel(providers []config.Provider, autoLaunch bool) Model`
- `func (m Model) Init() tea.Cmd`
- `func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)`
- `func (m Model) View() string`
- `func (m Model) SelectedProviderID() string`

要求：

- 支持上下移动
- 支持 `Enter` 进入确认态
- 支持 `q` / `Ctrl+C` 退出
- 预览区只显示键名，不显示值

**Step 4: Run test to verify it passes**

Run: `go test ./internal/tui -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/tui/model.go internal/tui/model_test.go internal/config/config.go
git commit -m "feat(tui): add provider selection model"
```

### Task 6: 组装应用流程并写失败测试

**Files:**
- Modify: `cmd/vibe-switch/main.go`
- Create: `internal/app/app.go`
- Create: `internal/app/app_test.go`
- Modify: `internal/config/config.go`
- Modify: `internal/settings/updater.go`
- Modify: `internal/launcher/claude.go`
- Modify: `internal/tui/model.go`

**Step 1: Write the failing test**

在 `internal/app/app_test.go` 中写应用主流程测试：

```go
func TestRunCreatesExampleConfigAndReturnsMessage(t *testing.T) {
    home := t.TempDir()
    runner := NewRunner(Dependencies{
        HomeDir: func() (string, error) { return home, nil },
    })

    result, err := runner.Run()

    if err != nil {
        t.Fatalf("Run() error = %v", err)
    }
    if result.Kind != ResultCreatedExampleConfig {
        t.Fatalf("result kind = %v", result.Kind)
    }
}
```

再补一个测试，验证确认供应商后会写入 `settings.json`，并在 `auto_launch_claude=true` 时调用启动器。

**Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestRunCreatesExampleConfigAndReturnsMessage -v`
Expected: FAIL with `undefined: NewRunner`

**Step 3: Write minimal implementation**

在 `internal/app/app.go` 中实现应用装配层：

- 解析用户目录
- 计算 `~/.vibe-switch/config.json` 与 `~/.claude/settings.json`
- 调用 `config.Load`
- 若生成示例配置则返回结果并退出
- 启动 TUI，获取选中 provider
- 调用 `settings` 更新文件
- 根据 `auto_launch_claude` 决定是否执行启动器

同时在 `cmd/vibe-switch/main.go` 中打印结果与错误。

**Step 4: Run test to verify it passes**

Run: `go test ./internal/app -v`
Expected: PASS

**Step 5: Commit**

```bash
git add cmd/vibe-switch/main.go internal/app/app.go internal/app/app_test.go internal/config/config.go internal/settings/updater.go internal/launcher/claude.go internal/tui/model.go
git commit -m "feat(app): wire config update and claude launch flow"
```

### Task 7: 更新文档与目录清单

**Files:**
- Modify: `README.md`
- Create: `cmd/README.md`
- Create: `internal/README.md`
- Create: `internal/config/README.md`
- Create: `internal/settings/README.md`
- Create: `internal/launcher/README.md`
- Create: `internal/tui/README.md`
- Create: `internal/app/README.md`

**Step 1: Write the failing doc check**

人工检查目录清单要求，确认每个新增目录都包含微架构说明文件。

**Step 2: Run doc verification**

Run: `rg --files cmd internal | rg 'README\\.md$'`
Expected: 输出所有新增目录的 `README.md`

**Step 3: Write minimal documentation**

更新根 `README.md`：

- 安装方式
- 配置文件位置
- 使用流程
- 示例配置

为每个新增目录补充 `<3 行摘要 + 文件职责列表` 的清单式说明。

**Step 4: Run doc verification again**

Run: `rg --files . | rg 'README\\.md$'`
Expected: 包含根目录、`docs/`、`docs/plans/` 及所有源码目录的 `README.md`

**Step 5: Commit**

```bash
git add README.md cmd/README.md internal/README.md internal/config/README.md internal/settings/README.md internal/launcher/README.md internal/tui/README.md internal/app/README.md
git commit -m "docs: add architecture manifests and usage guide"
```

### Task 8: 全量验证与交付检查

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Modify: `README.md`

**Step 1: Run focused tests**

Run: `go test ./internal/config ./internal/settings ./internal/launcher ./internal/tui ./internal/app -v`
Expected: PASS

**Step 2: Run full test suite**

Run: `go test ./...`
Expected: PASS

**Step 3: Run lint-style checks**

Run: `gofmt -w cmd/vibe-switch/main.go internal/**/*.go && go test ./...`
Expected: 所有 Go 文件格式化完成，测试保持 PASS

**Step 4: Build executable**

Run: `go build -o bin/vibe-switch ./cmd/vibe-switch`
Expected: PASS and generate `bin/vibe-switch`

**Step 5: Commit**

```bash
git add .
git commit -m "chore(release): verify vibe-switch build and tests"
```
