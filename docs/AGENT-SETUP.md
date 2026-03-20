# Agent Setup

Mimic works with any MCP-compatible AI coding agent. Choose your agent below.

## Quick Reference

| Agent | Setup Command |
|-------|---------------|
| OpenCode | `mimic setup opencode --global` |
| Claude Code | `mimic setup claude-code --global` |
| VS Code | `mimic setup vscode` |

---

## OpenCode

### Recommended: One-command setup

```bash
# Global install (recommended)
mimic setup opencode --global

# Local install (project only)
mimic setup opencode --local
```

This adds Mimic to your `~/.config/opencode/opencode.json` (global) or `.opencode/opencode.json` (local).

### Prerequisites

1. Install Mimic binary:
   ```bash
   # From source
   go build -o bin/mimic ./cmd/mimic
   
   # Or add to PATH
   mv bin/mimic ~/.local/bin/
   ```

2. Set your API key:
   ```bash
   export MIMIC_API_KEY="your-groq-api-key"
   ```

   Or create `.mimic/mimic_config.json`:
   ```json
   {
     "api_key": "your-groq-api-key",
     "base_url": "https://api.groq.com/openai/v1",
     "model": "llama-3.2-3b-instruct"
   }
   ```

### Manual Configuration

Add to `~/.config/opencode/opencode.json` (global) or `.opencode/opencode.json` (local):

```jsonc
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "mimic": {
      "type": "local",
      "command": ["mimic"],
      "enabled": true
    }
  }
 }
```

---

## Claude Code

### Recommended: One-command setup

```bash
# Global install (recommended)
mimic setup claude-code --global

# Local install (project only)
mimic setup claude-code --local
```

This adds Mimic to your `~/.claude/settings.json` (global) or `.claude/settings.json` (local).

### Manual Configuration

Add to `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "mimic": {
      "command": "mimic",
      "args": ["mcp"]
    }
  }
 }
```

---

## VS Code

Run the setup command to get configuration instructions:

```bash
mimic setup vscode
```

This prints the configuration for `.vscode/mcp.json`.

### Project-level (recommended for teams)

Create `.vscode/mcp.json` in your project:

```json
{
  "servers": {
    "mimic": {
      "command": "mimic",
      "args": ["mcp"]
    }
  }
 }
```

### User-level (all projects)

1. Open Command Palette (`Cmd+Shift+P` / `Ctrl+Shift+P`)
2. Run **MCP: Open User Configuration**
3. Add the server entry to your user `mcp.json`

---

## Any MCP Agent

The pattern is always the same — point your agent's MCP config to `mimic mcp` via stdio transport:

```json
{
  "command": "mimic",
  "args": ["mcp"]
}
```

---

## Setup Command Options

```bash
mimic setup <agent> [options]

Options:
  -g, --global    Install globally (user home directory)
  -l, --local     Install locally (project directory)
  --path <path>   Path to mimic binary (auto-detected if omitted)
```

---

## Verifying Setup

After setup, restart your agent and check that the Mimic tools are available:

- `mimic_save_context` — Save technical decisions, code snippets
- `mimic_save_session_summary` — Save end-of-session summaries
- `mimic_search_memory` — Search memories
- `mimic_delete_memory` — Soft-delete memories
- `mimic_update` — Update memory fields
- `mimic_get` — Get memory by ID
- `mimic_context` — Get recent memories

---

## Next Steps

1. Read [MEMORY-PROTOCOL.md](./MEMORY-PROTOCOL.md) to understand when to save
2. Add Mimic instructions to your agent's system prompt (see [INSTRUCTIONS.md](./INSTRUCTIONS.md))
