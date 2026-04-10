# internal/settings

用途：负责读取、合并并回写 `~/.claude/settings.json`，仅更新受管 env 键。  
约束：切换时清理旧供应商受管键并保留非受管键，不覆盖 `settings.json` 的其他字段。

## 文件清单

- `updater.go`：提供 `ManagedKeys`、`ApplyProvider`、`EnsureSettingsFile` 与 `WriteSettings`。
- `updater_test.go`：覆盖受管键替换、非法 JSON、未知供应商、`env` 结构异常与缺省文件创建。
