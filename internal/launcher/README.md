# internal/launcher

用途：封装 Claude CLI 启动命令，隔离命令构造与标准流透传。  
约束：启动失败必须返回错误，不吞掉执行异常。

## 文件清单

- `claude.go`：提供 `BuildClaudeCommand` 与 `RunClaude`，执行 `claude --dangerously-skip-permissions`。
- `claude_test.go`：校验命令参数、标准流透传与错误包装行为。
