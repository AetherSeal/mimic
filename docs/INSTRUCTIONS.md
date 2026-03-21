# Mimic Instructions for AI Agents

You can use the automated installer to inject these instructions:
`mimic setup opencode` or `mimic setup claude-code`

If you prefer to configure your agents manually, copy the relevant section below for your agent's system prompt or configuration.

---

## Mandatory Memory Protocol (Recommended)

For agents that support persistent system prompts (like OpenCode's `customInstructions` or Claude Code's `customInstructions`), copy and paste this exact text:

```markdown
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
```

---

## Compact Instructions

For agents with extremely limited prompt space (e.g., small `.cursorrules` files):

```markdown
# Mimic Memory Protocol
- **Start:** Call `mimic_context` to load history.
- **During:** Call `mimic_save` for bugfixes, decisions, & refactors.
- **End:** Call `mimic_save_session` to prevent progress loss.
FAILURE TO SAVE = LOST PROGRESS
```
