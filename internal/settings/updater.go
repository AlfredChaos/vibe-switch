// [Input] Claude settings JSON 内容、供应商定义与目标文件路径。
// [Output] 在保留无关字段的前提下更新受管 env 键。
// [Pos] 配置切换与磁盘写回之间的 settings 更新层。
package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"vibe-switch/internal/config"
)

func ApplyProvider(existing []byte, providers []config.Provider, providerID string) ([]byte, []string, error) {
	selectedProvider, err := findProvider(providers, providerID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to select provider: %w", err)
	}

	var payload map[string]any
	if len(existing) == 0 {
		payload = map[string]any{
			"env": map[string]any{},
		}
	} else if err := json.Unmarshal(existing, &payload); err != nil {
		return nil, nil, fmt.Errorf("failed to parse settings file: %w", err)
	}

	envMap, err := ensureEnvObject(payload)
	if err != nil {
		return nil, nil, err
	}

	for _, key := range ManagedKeys(providers) {
		delete(envMap, key)
	}
	for key, value := range selectedProvider.Env {
		envMap[key] = value
	}
	payload["env"] = envMap

	formatted, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal settings file: %w", err)
	}

	changedKeys := make([]string, 0, len(selectedProvider.Env))
	for key := range selectedProvider.Env {
		changedKeys = append(changedKeys, key)
	}
	sort.Strings(changedKeys)

	return append(formatted, '\n'), changedKeys, nil
}

func ManagedKeys(providers []config.Provider) []string {
	keySet := make(map[string]struct{})
	for _, provider := range providers {
		for key := range provider.Env {
			keySet[key] = struct{}{}
		}
	}

	keys := make([]string, 0, len(keySet))
	for key := range keySet {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	return keys
}

func EnsureSettingsFile(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err == nil {
		return content, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read settings file: %w", err)
	}

	minimal := []byte("{\n  \"env\": {}\n}\n")
	if err := WriteSettings(path, minimal); err != nil {
		return nil, err
	}

	return minimal, nil
}

func WriteSettings(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create settings directory: %w", err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("failed to write settings file: %w", err)
	}
	return nil
}

func ensureEnvObject(payload map[string]any) (map[string]any, error) {
	envValue, exists := payload["env"]
	if !exists || envValue == nil {
		envMap := map[string]any{}
		payload["env"] = envMap
		return envMap, nil
	}

	envMap, ok := envValue.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("settings env must be an object")
	}

	return envMap, nil
}

func findProvider(providers []config.Provider, providerID string) (config.Provider, error) {
	for _, provider := range providers {
		if provider.ID == providerID {
			return provider, nil
		}
	}

	return config.Provider{}, fmt.Errorf("provider not found: %s", providerID)
}
