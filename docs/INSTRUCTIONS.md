# Mimic Instructions for AI Agents

Copy the relevant section below for your agent's system prompt or configuration.

---

## Full Instructions

For agents that support persistent system prompts:

```
## Mimic Memory

You have access to Mimic persistent memory via MCP tools.

### Available Tools
- `mimic_save_context` — Save technical decisions, bug fixes, patterns, configurations
- `mimic_save_session_summary` — Save end-of-session summaries
- `mimic_search_memory` — Search memories with natural language
- `mimic_context` — Get recent memories (useful at session start)
- `mimic_update` — Update memory importance, tags, or content
- `mimic_get` — Retrieve a specific memory by ID
- `mimic_delete_memory` — Soft-delete mistaken memories

### When to Save
Save proactively after:
- Architecture decisions
- Bug fixes (especially non-obvious ones)
- Pattern discoveries
- Configuration changes
- Important refactoring

### Session Start
Call `mimic_context` to see recent work and recover context.

### Session End
Call `mimic_save_session_summary` with goals, accomplishments, and next steps.

### Compaction Recovery
After context resets or compaction, call `mimic_context` to recover session state.
```

---

## Compact Instructions

For agents with limited prompt space:

```
## Memory
Use Mimic MCP tools to save important decisions/bug fixes with mimic_save_context.
Call mimic_context at session start. Search with mimic_search_memory when needed.
Save session summaries before ending.
```

---

## OpenCode Configuration

Add to your `opencode.json` MCP section:

```jsonc
{
  "mcp": {
    "mimic": {
      "type": "local",
      "command": ["mimic"],
      "enabled": true
    }
  }
}
```

Add to system prompt section or instructions:

```
## Memory
You have access to Mimic persistent memory.
- mimic_save_context: Save decisions, fixes, patterns
- mimic_search_memory: Find past context
- mimic_context: Recent memories at start
Save proactively. Call mimic_context after compaction.
```

---

## Claude Code Configuration

Add to `.claude/settings.json`:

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

Add to `CLAUDE.md`:

```
## Memory
You have Mimic persistent memory via MCP tools.
- mimic_save_context: Save decisions/fixes
- mimic_search_memory: Find past context  
- mimic_context: Recent memories
Save proactively. Call mimic_context after compaction.
```

---

## VS Code / Copilot

Create a prompt file and add to your agent instructions:

**File:** `mimic-memory.md`

```
## Mimic Memory
Save important decisions, bug fixes, and patterns with mimic_save_context.
Call mimic_context at session start for recent context.
Search with mimic_search_memory when relevant work is mentioned.
Save session summaries at the end of significant sessions.
```

---

## Cursor / Windsurf

Add to `.cursorrules` or `.windsurfrules`:

```
## Memory
You have access to Mimic persistent memory.
- mimic_save_context: Save decisions, fixes, patterns
- mimic_search_memory: Find past context
- mimic_context: Recent memories
Save proactively after significant work.
```
