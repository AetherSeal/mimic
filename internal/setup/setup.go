package setup

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Scope string

const (
	ScopeGlobal Scope = "global"
	ScopeLocal  Scope = "local"
	ScopeAsk    Scope = "ask"
)

type SetupConfig struct {
	Scope      Scope
	BinaryPath string
}

func DetectBinaryPath() string {
	execName := "mimic"
	if runtime.GOOS == "windows" {
		execName = "mimic.exe"
	}

	if path, err := exec.LookPath(execName); err == nil {
		return path
	}

	if path, err := exec.LookPath("./bin/mimic"); err == nil {
		return path
	}

	homeDir, _ := os.UserHomeDir()
	localBin := filepath.Join(homeDir, ".local", "bin", execName)
	if _, err := os.Stat(localBin); err == nil {
		return localBin
	}

	cwd, _ := os.Getwd()
	binPath := filepath.Join(cwd, "bin", execName)
	if _, err := os.Stat(binPath); err == nil {
		return binPath
	}

	return execName
}

func SetupOpenCode(cfg SetupConfig) error {
	binaryPath := cfg.BinaryPath
	if binaryPath == "" {
		binaryPath = DetectBinaryPath()
	}

	var configPath string

	switch cfg.Scope {
	case ScopeLocal:
		cwd, _ := os.Getwd()
		configPath = filepath.Join(cwd, ".opencode", "opencode.json")
		if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	case ScopeGlobal:
		homeDir, _ := os.UserHomeDir()
		if runtime.GOOS == "windows" {
			configPath = filepath.Join(os.Getenv("APPDATA"), "opencode", "opencode.json")
		} else {
			configPath = filepath.Join(homeDir, ".config", "opencode", "opencode.json")
		}
		if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	default:
		return fmt.Errorf("scope must be 'global' or 'local' for OpenCode setup")
	}

	mcpConfig := map[string]interface{}{
		"mimic": map[string]interface{}{
			"type":    "local",
			"command": []string{binaryPath},
			"enabled": true,
		},
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		newConfig := map[string]interface{}{
			"$schema": "https://opencode.ai/config.json",
			"mcp":     mcpConfig,
		}
		return writeConfigFile(configPath, newConfig)
	}

	return addMCPToExistingConfig(configPath, "mimic", mcpConfig)
}

func SetupClaudeCode(cfg SetupConfig) error {
	binaryPath := cfg.BinaryPath
	if binaryPath == "" {
		binaryPath = DetectBinaryPath()
	}

	var configPath string

	switch cfg.Scope {
	case ScopeLocal:
		cwd, _ := os.Getwd()
		configPath = filepath.Join(cwd, ".claude", "settings.json")
		if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	case ScopeGlobal:
		homeDir, _ := os.UserHomeDir()
		if runtime.GOOS == "windows" {
			configPath = filepath.Join(os.Getenv("APPDATA"), "claude", "settings.json")
		} else {
			configPath = filepath.Join(homeDir, ".claude", "settings.json")
		}
		if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	default:
		return fmt.Errorf("scope must be 'global' or 'local' for Claude Code setup")
	}

	mcpConfig := map[string]interface{}{
		"command": binaryPath,
		"args":    []string{"mcp"},
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		newConfig := map[string]interface{}{
			"mcpServers": map[string]interface{}{
				"mimic": mcpConfig,
			},
		}
		return writeConfigFile(configPath, newConfig)
	}

	return addMCPServerToClaude(configPath, "mimic", mcpConfig)
}

func GetVSCodeInstructions(binaryPath string) string {
	if binaryPath == "" {
		binaryPath = DetectBinaryPath()
	}

	execName := filepath.Base(binaryPath)
	if runtime.GOOS == "windows" && !strings.HasSuffix(execName, ".exe") {
		execName += ".exe"
	}

	return fmt.Sprintf(`# VS Code MCP Setup

Add to your .vscode/mcp.json (project-level):

{
  "servers": {
    "mimic": {
      "command": "%s",
      "args": ["mcp"]
    }
  }
 }

For user-level config (all projects), use:
- macOS: ~/Library/Application Support/Code/User/mcp.json
- Linux: ~/.config/Code/User/mcp.json
- Windows: %%APPDATA%%\\Code\\User\\mcp.json
`, execName)
}

func writeConfigFile(path string, config map[string]interface{}) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	fmt.Printf("Created config at: %s\n", path)
	return nil
}

func addMCPToExistingConfig(path, name string, mcpConfig map[string]interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		if strings.TrimSpace(string(data)) == "" {
			config = map[string]interface{}{}
		} else {
			return fmt.Errorf("failed to parse config: %w", err)
		}
	}

	if config["$schema"] == nil {
		config["$schema"] = "https://opencode.ai/config.json"
	}

	if config["mcp"] == nil {
		config["mcp"] = map[string]interface{}{}
	}

	mcp, ok := config["mcp"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("mcp section in config is not valid")
	}

	if _, exists := mcp[name]; exists {
		fmt.Printf("MCP server '%s' already exists in config. Updating...\n", name)
	}

	mcp[name] = mcpConfig
	config["mcp"] = mcp

	output, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}

	if err := os.WriteFile(path, output, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	fmt.Printf("Added mimic to MCP servers in: %s\n", path)
	return nil
}

func addMCPServerToClaude(path, name string, mcpConfig map[string]interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		if strings.TrimSpace(string(data)) == "" {
			config = map[string]interface{}{}
		} else {
			return fmt.Errorf("failed to parse config: %w", err)
		}
	}

	if config["mcpServers"] == nil {
		config["mcpServers"] = map[string]interface{}{}
	}

	mcpServers, ok := config["mcpServers"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("mcpServers section in config is not valid")
	}

	if _, exists := mcpServers[name]; exists {
		fmt.Printf("MCP server '%s' already exists in config. Updating...\n", name)
	}

	mcpServers[name] = mcpConfig
	config["mcpServers"] = mcpServers

	output, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}

	if err := os.WriteFile(path, output, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	fmt.Printf("Added mimic to mcpServers in: %s\n", path)
	return nil
}
