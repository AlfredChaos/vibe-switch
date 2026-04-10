// [Input] 本地进程环境与 Claude CLI 可执行文件。
// [Output] 生成并执行 Claude 启动命令，透传标准输入输出。
// [Pos] 启动层，供切换完成后按需拉起 Claude Code。
package launcher

import (
	"fmt"
	"os"
	"os/exec"
)

var buildClaudeCommand = BuildClaudeCommand

func BuildClaudeCommand() *exec.Cmd {
	return exec.Command("claude", "--dangerously-skip-permissions")
}

func RunClaude() error {
	cmd := buildClaudeCommand()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run claude command: %w", err)
	}

	return nil
}
