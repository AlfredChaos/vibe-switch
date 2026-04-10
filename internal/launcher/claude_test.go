// [Input] 启动命令构造行为与运行时命令注入。
// [Output] 校验 Claude 启动参数、标准流透传与错误包装。
// [Pos] internal/launcher 的回归测试层，保障启动器行为稳定。
package launcher

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildClaudeCommand(t *testing.T) {
	cmd := BuildClaudeCommand()

	if got := filepath.Base(cmd.Path); got != "claude" {
		t.Fatalf("command path = %q, want basename %q", cmd.Path, "claude")
	}
	if !reflect.DeepEqual(cmd.Args, []string{"claude", "--dangerously-skip-permissions"}) {
		t.Fatalf("args = %v", cmd.Args)
	}
}

func TestRunClaudePassesThroughStandardStreams(t *testing.T) {
	originalBuilder := buildClaudeCommand
	t.Cleanup(func() {
		buildClaudeCommand = originalBuilder
	})

	var captured *exec.Cmd
	buildClaudeCommand = func() *exec.Cmd {
		captured = exec.Command("sh", "-c", "exit 0")
		return captured
	}

	if err := RunClaude(); err != nil {
		t.Fatalf("RunClaude() error = %v", err)
	}

	if captured == nil {
		t.Fatalf("expected injected command to be captured")
	}
	if captured.Stdin != os.Stdin {
		t.Fatalf("stdin not passed through")
	}
	if captured.Stdout != os.Stdout {
		t.Fatalf("stdout not passed through")
	}
	if captured.Stderr != os.Stderr {
		t.Fatalf("stderr not passed through")
	}
}

func TestRunClaudeReturnsWrappedError(t *testing.T) {
	originalBuilder := buildClaudeCommand
	t.Cleanup(func() {
		buildClaudeCommand = originalBuilder
	})

	buildClaudeCommand = func() *exec.Cmd {
		return exec.Command("sh", "-c", "exit 7")
	}

	err := RunClaude()
	if err == nil {
		t.Fatalf("expected RunClaude() to return error")
	}
	if !strings.Contains(err.Error(), "failed to run claude command") {
		t.Fatalf("unexpected error: %v", err)
	}
}
