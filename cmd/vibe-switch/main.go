// [Input] 终端标准输入输出与应用编排层返回的执行结果。
// [Output] 运行 `vibe-switch` 主流程并输出可读结果。
// [Pos] cmd 层 CLI 入口，负责调用 app.Runner 并处理进程退出码。
package main

import (
	"fmt"
	"os"
	"strings"

	"vibe-switch/internal/app"
)

func main() {
	runner := app.NewRunner(app.Dependencies{})
	result, err := runner.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "vibe-switch failed:", err)
		os.Exit(1)
	}

	switch result.Kind {
	case app.ResultCreatedExampleConfig:
		fmt.Printf("Example config created at %s\n", result.ConfigPath)
		fmt.Println("Please fill provider credentials and run vibe-switch again.")
	case app.ResultCancelled:
		fmt.Println("Selection cancelled. Settings were not changed.")
	case app.ResultSwitched:
		fmt.Printf("Switched provider: %s\n", result.ProviderID)
		fmt.Printf("Settings file updated: %s\n", result.SettingsPath)
		if len(result.UpdatedKeys) > 0 {
			fmt.Printf("Updated env keys: %s\n", strings.Join(result.UpdatedKeys, ", "))
		} else {
			fmt.Println("Updated env keys: none")
		}
		if result.AutoLaunch {
			fmt.Println("Claude launched with --dangerously-skip-permissions.")
		}
	default:
		fmt.Println("No action performed.")
	}
}
