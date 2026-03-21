package setup

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const memoryProtocol = `
# MANDATORY MEMORY PROTOCOL
You have access to Mimic, a persistent memory system. You MUST follow these rules:

1. **SESSION START (MANDATORY)**
   Call mimic_context FIRST before doing any work to load recent memories and avoid working blind.

2. **DURING SESSION**
   Call mimic_save after:
   - Bug fixes (especially non-obvious ones)
   - Architecture or configuration decisions
   - Pattern discoveries or refactoring
   *Tip: Use the topic_key parameter to track evolving topics. Same key updates existing memory instead of creating new.*

3. **PAST WORK**
   Call mimic_search whenever the user asks about past work, previous decisions, or context.

4. **SESSION END (MANDATORY)**
   Call mimic_save_session BEFORE ending. This preserves progress between sessions.

**CRITICAL:** Without saving to Mimic, all progress is lost at session end. The next session starts blind.
`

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
	execPath, err := os.Executable()
	if err == nil {
		// Try to evaluate symlinks to get the real path
		realPath, err := filepath.EvalSymlinks(execPath)
		if err == nil {
			return realPath
		}
		return execPath
	}

	execName := "mimic"
	if runtime.GOOS == "windows" {
		execName = "mimic.exe"
	}
	
	if path, err := exec.LookPath(execName); err == nil {
		return path
	}

	return execName
}

func promptUser(question string) bool {
	fmt.Print(question + " [Y/n]: ")
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return true // Default to true if stdin is closed or error
	}
	answer = strings.TrimSpace(strings.ToLower(answer))
	return answer == "" || answer == "y" || answer == "yes"
}

func appendClaudeInstructions(config map[string]interface{}) {
	current, _ := config["customInstructions"].(string)
	if !strings.Contains(current, "MANDATORY MEMORY PROTOCOL") {
		if current != "" {
			current += "\n\n"
		}
		config["customInstructions"] = current + strings.TrimSpace(memoryProtocol)
		fmt.Println("Added Mandatory Memory Protocol to Claude Code custom instructions.")
	} else {
		fmt.Println("Mandatory Memory Protocol is already present in Claude Code custom instructions.")
	}
}

func appendOpenCodeInstructions(config map[string]interface{}, scope Scope) error {
	var mimicDir string
	if scope == ScopeGlobal {
		homeDir, _ := os.UserHomeDir()
		mimicDir = filepath.Join(homeDir, ".mimic")
	} else {
		cwd, _ := os.Getwd()
		mimicDir = filepath.Join(cwd, ".mimic")
	}

	if err := os.MkdirAll(mimicDir, 0755); err != nil {
		return fmt.Errorf("failed to create .mimic directory: %w", err)
	}

	instructionsPath := filepath.Join(mimicDir, "mimic-instructions.md")
	
	// Write the protocol to the file
	err := os.WriteFile(instructionsPath, []byte(strings.TrimSpace(memoryProtocol)), 0644)
	if err != nil {
		return fmt.Errorf("failed to write instructions file: %w", err)
	}

	// Read existing instructions array
	var instructions []interface{}
	if existing, ok := config["instructions"].([]interface{}); ok {
		instructions = existing
	}

	// Check if it's already in the array
	alreadyExists := false
	for _, inst := range instructions {
		if str, ok := inst.(string); ok && str == instructionsPath {
			alreadyExists = true
			break
		}
	}

	if !alreadyExists {
		instructions = append(instructions, instructionsPath)
		config["instructions"] = instructions
		fmt.Printf("Added %s to OpenCode instructions array.\n", instructionsPath)
	} else {
		fmt.Println("Mandatory Memory Protocol is already linked in OpenCode instructions.")
	}

	return nil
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
		"type":    "local",
		"command": []string{binaryPath},
		"enabled": true,
	}

	addProtocol := promptUser("Would you like to add the Mandatory Memory Protocol to your agent's custom instructions?")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		newConfig := map[string]interface{}{
			"$schema": "https://opencode.ai/config.json",
			"mcp": map[string]interface{}{
				"mimic": mcpConfig,
			},
		}
		if addProtocol {
			if err := appendOpenCodeInstructions(newConfig, cfg.Scope); err != nil {
				return err
			}
		}
		return writeConfigFile(configPath, newConfig)
	}

	return addMCPToExistingConfig(configPath, "mimic", mcpConfig, addProtocol, cfg.Scope)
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

	addProtocol := promptUser("Would you like to add the Mandatory Memory Protocol to your agent's custom instructions?")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		newConfig := map[string]interface{}{
			"mcpServers": map[string]interface{}{
				"mimic": mcpConfig,
			},
		}
		if addProtocol {
			appendClaudeInstructions(newConfig)
		}
		return writeConfigFile(configPath, newConfig)
	}

	return addMCPServerToClaude(configPath, "mimic", mcpConfig, addProtocol)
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
- Windows: %%APPDATA%%\Code\User\mcp.json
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

func addMCPToExistingConfig(path, name string, mcpConfig map[string]interface{}, addProtocol bool, scope Scope) error {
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

	if addProtocol {
		if err := appendOpenCodeInstructions(config, scope); err != nil {
			return err
		}
	}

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

func addMCPServerToClaude(path, name string, mcpConfig map[string]interface{}, addProtocol bool) error {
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

	if addProtocol {
		appendClaudeInstructions(config)
	}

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
