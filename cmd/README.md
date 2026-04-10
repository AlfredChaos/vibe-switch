# cmd

用途：存放可执行命令入口，仅负责调用编排层并输出 CLI 结果。  
约束：每个命令目录对应一个独立二进制入口，不直接承载业务逻辑。

## 文件清单

- `vibe-switch/main.go`：`vibe-switch` 入口，调用 `internal/app.Runner` 并处理退出码与输出文案。
