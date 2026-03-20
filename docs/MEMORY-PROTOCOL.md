# Memory Protocol

Guidelines for when and how to use Mimic memory tools effectively.

## Core Principle

**Save proactively, search intelligently.**

Don't wait to be asked. If you've made a decision, fixed a bug, or discovered something important, save it.

---

## When to Save

### Save After Significant Work

Use `save_context` after:
- **Architecture decisions** — "We chose PostgreSQL over MongoDB because..."
- **Bug fixes** — "Fixed nil pointer panic in auth middleware by adding nil check"
- **Pattern discoveries** — "Best practice: always use dependency injection in Go"
- **Configuration changes** — "Updated CORS settings to allow localhost:3000"
- **Refactoring decisions** — "Split large service into smaller domain packages"

### Save at Session End

Use `save_session_summary` before ending a session:
- Goals accomplished
- Discoveries made
- Files modified
- Next steps

### Save Prompt Templates

Use `save_context` with `type: "prompt"` when saving useful prompts.

---

## When to Search

### Reactive Search

Search when the user asks:
- "Do we have any memory about authentication?"
- "Remember what we decided about the database?"
- "Has this bug been fixed before?"

### Proactive Search

Search at session start:
```
mimic_context (limit: 5-10)
```

This gives you recent context to understand what the user has been working on.

### Before New Work

Search for related context before starting new features:
- "Similar features we built before"
- "Existing patterns for this type of work"
- "Related architecture decisions"

---

## Tool Reference

### save_context

```json
{
  "name": "save_context",
  "arguments": {
    "content": "Detailed description of the decision, fix, or pattern..."
  }
}
```

**Best for:** Technical decisions, bug fixes, patterns, configurations.

### save_session_summary

```json
{
  "name": "save_session_summary",
  "arguments": {
    "content": "Session goals: ...\nAccomplished: ...\nDiscoveries: ...\nNext steps: ..."
  }
}
```

**Best for:** End-of-session summaries, brainstorming sessions.

### search_memory

```json
{
  "name": "search_memory",
  "arguments": {
    "query": "authentication middleware"
  }
}
```

Returns top 5 relevant memories with full details.

### mimic_context

```json
{
  "name": "mimic_context",
  "arguments": {
    "limit": 10
  }
}
```

**Best for:** Session start, understanding recent work.

### mimic_update

```json
{
  "name": "mimic_update",
  "arguments": {
    "id": 42,
    "importance": 8,
    "tags": "auth, security, production"
  }
}
```

**Best for:** Updating importance after realizing significance, adding tags.

### mimic_get

```json
{
  "name": "mimic_get",
  "arguments": {
    "id": 42
  }
}
```

**Best for:** Getting full details of a specific memory.

---

## Session Lifecycle

### Session Start

1. Call `mimic_context` to see recent work
2. Check if any memories relate to current task
3. Search if needed

### During Session

1. After significant decisions: `save_context`
2. After bug fixes: `save_context`
3. When finding useful patterns: `save_context`
4. Update importance if you realize something is more/less important

### Session End

1. `save_session_summary` with goals, accomplishments, next steps
2. Agent will pick up context in next session

---

## Compaction Recovery

When your agent compacts (summarizes context to free space), it may lose memory of Mimic.

Add to your agent's system prompt or memory:

```
After context resets or compaction, call mimic_context to recover session state.
```

---

## Quality Guidelines

### Good Content

```json
{
  "content": "Fixed race condition in user cache by adding mutex. The issue was concurrent reads/writes without synchronization causing intermittent panics. Solution: use sync.RWMutex with ReadLock for Get() and WriteLock for Set()."
}
```

### Less Good Content

```json
{
  "content": "Fixed a bug"
}
```

### Tips

- Include **what**, **why**, and **how** when relevant
- Include file paths or patterns if specific
- Mention consequences of the decision
- Note lessons learned

---

## Importance Guidelines

| Score | When to Use |
|-------|-------------|
| 1-3 | Minor fixes, experiments, temporary workarounds |
| 4-7 | Standard work, regular features, typical fixes |
| 8-10 | Critical architecture decisions, major refactors, production bugs |

You can update importance later with `mimic_update` if you realize something was more or less important than initially assessed.
