# internal/config

用途：负责 `~/.vibe-switch/config.json` 的示例生成、加载与校验。  
约束：配置缺失时自动写入示例文件，读取成功后必须通过结构校验。

## 文件清单

- `config.go`：定义 `Config/Provider` 模型、`Load`、`Validate` 与 `Example`。
- `config_test.go`：覆盖示例配置生成、重复 `id`、空 `providers/name/env` 等校验场景。
