# Mimic - AI Memory for Coding Agents

**Automatic memory that remembers so you don't have to.**

Mimic is a persistent memory system for AI coding agents that automatically captures decisions, patterns, and context - saving you from repeating work and losing progress between sessions.

## Features

- **Automatic Memory** - Mimic tracks your work and saves important decisions automatically
- **Instant Recall** - Search past context with natural language
- **Topic Tracking** - Revisit evolving topics with full history
- **Smart Deduplication** - No more duplicate memories
- **Agent-Friendly** - Works with OpenCode, Claude Code, VS Code, and any MCP-compatible agent
- **Local & Private** - All data stays on your machine
- **Free Tier Friendly** - Uses Groq's free API (no OpenAI costs)

## Quick Start (5 minutes)

### 1. Install

```bash
bash -c "$(curl -fsSL https://raw.githubusercontent.com/AetherSeal/mimic/master/install.sh)"
```

The interactive installer handles everything:
- Prompts for **Global** or **Local** installation
- Downloads a **Pre-built Binary** (fast) or builds from source
- Automatically configures your PATH
- Sets up configuration files

### 2. Get API Key (free)

1. Go to [console.groq.com/keys](https://console.groq.com/keys)
2. Create account (free)
3. Generate new API key
4. Copy the key

### 3. Configure

Edit `~/.mimic/mimic_config.json`:

```json
{
  "api_key": "gsk_xxxxxxxxxxxx",
  ...
}
```

### 4. Done!

Restart OpenCode. Mimic will automatically:
- Ask to load memories at session start
- Remind you to save important work
- Auto-capture decisions on file changes

## Installation Options

### Automatic (Recommended)

```bash
bash -c "$(curl -fsSL https://raw.githubusercontent.com/AetherSeal/mimic/master/install.sh)"
```
*This installer supports Linux, macOS, and Windows (WSL). It will automatically download the correct pre-built binary for your system.*

### Manual / Advanced

If you prefer to build from source manually:

```bash
# Install Go 1.21+ (if not installed)
# https://go.dev/dl/

# Clone and build
git clone https://github.com/AetherSeal/mimic
cd mimic
go build -o mimic ./cmd/mimic
```

## Configuration

All settings are in `~/.mimic/mimic_config.json`:

```json
{
  "api_key": "YOUR_API_KEY",
  "base_url": "https://api.groq.com/openai/v1",
  "model": "llama-3.1-8b-instant",
  "db_path": "./.mimic/mimic.sqlite"
}
```

### Important Settings

| Setting | Default | Description |
|---------|---------|-------------|
| `api_key` | Required | Your Groq API key |
| `model` | `llama-3.1-8b-instant` | LLM model (free tier recommended) |

### Automation Settings

These are **optional**. All are enabled by default but can be disabled:

| Setting | Default | What It Does |
|---------|---------|--------------|
| `auto_summarize_enabled` | `true` | Auto-save summary after inactivity |
| `auto_inactivity_threshold_mins` | `15` | Minutes of inactivity before auto-summary |
| `passive_capture_enabled` | `true` | Auto-capture decisions from file changes |
| `context_reminder_threshold` | `10` | Remind after N tool calls without save |
| `auto_save_on_changes_enabled` | `true` | Save on significant file changes |

**To disable automation**, set to `false`:

```json
{
  "auto_summarize_enabled": false,
  "passive_capture_enabled": false,
  "auto_save_on_changes_enabled": false
}
```

### All Settings

```json
{
  "api_key": "YOUR_API_KEY",
  "base_url": "https://api.groq.com/openai/v1",
  "model": "llama-3.1-8b-instant",
  "db_path": "./.mimic/mimic.sqlite",
  
  "categories": [
    "Architecture",
    "Bugfix",
    "Feature",
    "Refactor",
    "Configuration",
    "Snippet",
    "Session Summary"
  ],
  
  "importance_rubric": "1-3: Minor, 4-7: Standard, 8-10: Critical",
  "min_tags": 3,
  "max_tags": 5,
  
  "dedupe_window_mins": 15,
  
  "auto_summarize_enabled": true,
  "auto_summarize_interval_mins": 30,
  "auto_inactivity_threshold_mins": 15,
  "passive_capture_enabled": true,
  "context_reminder_threshold": 10,
  "auto_save_on_changes_enabled": true,
  "significant_changes_threshold": 3
}
```

## For AI Agents

### OpenCode

```bash
./mimic setup opencode
```

### Claude Code

```bash
./mimic setup claude-code
```

### VS Code

```bash
./mimic setup vscode
```

### Any MCP Agent

Add to your MCP config:

```json
{
  "command": "path/to/mimic",
  "args": ["mcp"]
}
```

## Available Tools

| Tool | When to Use |
|------|-------------|
| `mimic_context` | Session start, load recent memories |
| `mimic_save` | After bugfixes, decisions, patterns |
| `mimic_save_session` | Before ending session |
| `mimic_search` | "What did we decide about..." |
| `mimic_update` | Update importance/tags |
| `mimic_get` | Get specific memory by ID |
| `mimic_delete` | Remove mistaken memories |

## How Mimic Works

### Session Flow

```
┌──────────────────────────────────────────────────────────────┐
│                      OpenCode Session                         │
├──────────────────────────────────────────────────────────────┤
│                                                               │
│  START                                                         │
│  │                                                             │
│  ├─► mimic_context  ──► Shows recent memories                  │
│  │                     ("Here's what we did last time...")    │
│  │                                                             │
│  WORK                                                          │
│  │                                                             │
│  ├─► File edits                                               │
│  ├─► mimic_save  ────► Important decisions saved               │
│  │                     (Or auto-captured!)                    │
│  │                                                             │
│  │  [After 10 tool calls]                                     │
│  ├─► Reminder: "Save your progress!"                           │
│  │                                                             │
│  │  [After 15 min idle]                                       │
│  └─► Auto-summary saved                                       │
│                                                               │
│  END                                                           │
│  │                                                             │
│  └─► mimic_save_session ──► Summary preserved                   │
│                                                               │
└──────────────────────────────────────────────────────────────┘
```

### Topic Keys

When you save with the same topic key, Mimic **updates** instead of creating duplicates:

```
mimic_save({
  content: "Added JWT validation to auth middleware",
  topic_key: "auth-middleware"
})

// Later, same topic:
mimic_save({
  content: "Updated JWT to support RS256 algorithm",
  topic_key: "auth-middleware"
})

// Result: One memory, revision_count = 2
```

### Deduplication

Mimic prevents duplicate memories:
- Same content within 15 minutes → Updates existing
- Normalized matching (lowercase, trimmed) → Catches variations
- `duplicate_count` tracks how often seen

## Troubleshooting

### "API key required"

1. Get key from [console.groq.com/keys](https://console.groq.com/keys)
2. Add to `~/.mimic/mimic_config.json`
3. Restart OpenCode

### "Tools not appearing"

1. Check OpenCode MCP config: `~/.config/opencode/opencode.json`
2. Ensure `mimic` is listed in `mcp` section
3. Try: `./mimic setup opencode` again

### "Rate limit exceeded"

Groq free tier: 30 requests/min, 14,400/day

If hitting limits:
1. Disable automation in config
2. Or upgrade to Groq Developer plan

### "Mimic not remembering"

1. Check database exists: `ls -la .mimic/`
2. Verify permissions: `chmod +w .mimic/`
3. Check logs for errors

## Security

### Protecting Your API Key

Your API key is stored locally in `~/.mimic/mimic_config.json`.

⚠️ **Never commit this file to git!**

| File | Safe to Commit? |
|------|----------------|
| `.mimic/mimic_config.json.example` | ✅ Yes |
| `.mimic/mimic_config.json` | ❌ No |
| `.env.example` | ✅ Yes |
| `.env` | ❌ No |

### Using Environment Variables (Recommended)

```bash
export MIMIC_API_KEY="gsk_xxxxx"
./mimic
```

### Pre-commit Hook

To prevent accidental secret commits:

```bash
cp scripts/pre-commit.sh .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

See [SECURITY.md](SECURITY.md) for full security guidelines.

## Data Location

| Data | Location |
|------|----------|
| Config | `~/.mimic/mimic_config.json` |
| Database | `~/.mimic/mimic.sqlite` |
| Logs | Stderr output |

## Uninstallation

```bash
# Remove binary
rm -f ./mimic

# Remove config (optional)
rm -rf ~/.mimic

# Remove OpenCode integration
# Edit ~/.config/opencode/opencode.json and remove mimic entry
```

## License

MIT

## Contributing

Issues and PRs welcome!

---

**Mimic** - Memory that works while you code.
