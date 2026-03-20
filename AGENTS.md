# Mimic Memory - AGENT RULES

## MANDATORY MEMORY PROTOCOL

You have access to **Mimic**, a persistent memory system. You MUST follow these rules:

### SESSION START (MANDATORY)
**Call `mimic_context` FIRST** before doing any work. This loads recent memories and prevents working blind.

### DURING SESSION
**After each of these events, call `mimic_save`:**
- Bug fixes (especially non-obvious ones)
- Architecture decisions
- Pattern discoveries or best practices
- Configuration changes
- Refactoring decisions

**When the user asks about past work, call `mimic_search`.**

### SESSION END (MANDATORY)
**Call `mimic_save_session` BEFORE ending.** This preserves progress between sessions.

### COMPACTION RECOVERY
After context resets or compaction, **call `mimic_context`** to recover session state.

---

## AVAILABLE TOOLS

| Tool | When to Use |
|------|-------------|
| `mimic_context` | Session start, after compaction |
| `mimic_save` | After bugfixes, decisions, patterns |
| `mimic_save_session` | Before ending session |
| `mimic_search` | User asks about past work |
| `mimic_update` | Update importance/tags of existing memory |
| `mimic_get` | Get specific memory by ID |
| `mimic_delete` | Soft-delete mistaken entries |

---

## TOPIC KEYS

Use `topic_key` parameter to track evolving topics:
- Same `topic_key` updates existing memory instead of creating new
- Auto-generated from first 5 words if not provided
- Tracks `revision_count` - useful for seeing how often a topic was revisited

**Example:**
```
mimic_save({
  content: "Updated authentication to use JWT tokens",
  topic_key: "auth-implementation"  // Optional: updates existing if same key
})
```

---

## DEDUPLICATION

Mimic automatically deduplicates:
- Exact content matches update existing memory
- Normalized content (lowercase, trimmed) within 15-min window dedupes
- Tracks `duplicate_count` for frequently repeated info

---

## AUTOMATION FEATURES

Mimic has built-in automation to reduce manual save burden:

### Auto-Summarize
- After 15 minutes of inactivity with unsaved work
- Automatically generates a session summary
- Uses Groq (free tier) - doesn't use your agent's quota

### Passive Capture
- Detects significant file changes
- Auto-extracts decisions from activity
- Saves to memory without explicit calls

### Context Reminders
- After 10+ tool calls without saving
- Shows reminder in `mimic_context` output
- Encourages you to save progress

### Auto-Save on Changes
- After 3+ significant file changes
- Captures decisions automatically

**All automation uses Groq's free tier** - doesn't affect your agent's context window or API quota.

---

## FAILURE TO FOLLOW THESE RULES

Without saving to Mimic, **all progress is lost** at session end. The next session starts blind with no memory of previous work.

---

## Technical Details

- **Mimic** stores memories in SQLite with FTS5 search
- **LLM extraction** automatically generates tags, summaries, and importance scores
- **Topic Keys** for tracking revisions to evolving topics
- **Deduplication** prevents duplicate memories
- **Automation** uses Groq free tier (doesn't affect agent quota)
- **Config:** `./.mimic/mimic_config.json`
- **Database:** `./.mimic/mimic.sqlite`
