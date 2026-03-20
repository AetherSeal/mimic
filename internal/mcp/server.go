package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/aetherseal/mimic/internal/config"
	"github.com/aetherseal/mimic/internal/db"
	"github.com/aetherseal/mimic/internal/llm"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const criticalReminder = `

================================================================================
=========================== !! CRITICAL REMINDER !! ============================
================================================================================
YOU MUST USE MIMIC TO SAVE IMPORTANT DECISIONS, BUGFIXES, AND ARCHITECTURAL
CHANGES EVERY TIME. IF YOU SKIP SAVING, THE NEXT SESSION WILL HAVE NO TRACK
OF YOUR PROGRESS AND YOU WILL LOSE CONTEXT.

REQUIRED HABITS:
- ALWAYS call mimic_save after significant work (bugfixes, decisions, patterns)
- ALWAYS call mimic_save_session before ending a session
- ALWAYS call mimic_context at the start of a new session

FAILURE TO SAVE = LOST PROGRESS = STARTING FROM SCRATCH
================================================================================
================================================================================`

const sessionStartPrompt = `You MUST call mimic_context FIRST before doing any work. This loads your recent memories and prevents working blind.

` + criticalReminder + `

Next action: Call mimic_context with limit=10 to load recent memories.`

const sessionEndPrompt = `You MUST call mimic_save_session BEFORE ending. This is your ONLY way to preserve progress between sessions.

` + criticalReminder + `

Next action: Call mimic_save_session with a summary of goals, accomplishments, and next steps.`

const memoryProtocolPrompt = `MIMIC MEMORY PROTOCOL - Follow these rules strictly:

` + criticalReminder + `

WHEN TO SAVE:
- After bugfixes (especially non-obvious ones)
- After architecture decisions
- After discovering patterns or best practices
- After configuration changes
- After refactoring decisions

WHEN TO SEARCH:
- Before starting new tasks (call mimic_search)
- When user asks about past work ("remember", "did we decide")
- To avoid repeating mistakes

SESSION LIFECYCLE:
- SESSION START: Call mimic_context first
- DURING SESSION: Call mimic_save after significant work
- SESSION END: Call mimic_save_session before stopping

TOOLS:
- mimic_save: Save technical decisions, bugfixes, patterns
- mimic_search: Find past context
- mimic_context: Load recent memories (session start)
- mimic_save_session: Preserve session progress (session end)
- mimic_update: Update importance/tags of existing memories`

type Server struct {
	mcpServer     *server.MCPServer
	db            *db.DB
	extractor     *llm.Extractor
	cfg           *config.Config
	tracker       *ActivityTracker
	autoSummarize *time.Ticker
	stopChan      chan struct{}
}

// NewServer initializes the MCP standard I/O handlers and tools.
func NewServer(database *db.DB, extractor *llm.Extractor, cfg *config.Config) *Server {
	s := server.NewMCPServer("mimic", "1.0.0", server.WithLogging())

	tracker := NewActivityTracker(
		cfg.AutoInactivityThresholdMins,
		cfg.ContextReminderThreshold,
		cfg.SignificantChangesThreshold,
	)

	srv := &Server{
		mcpServer: s,
		db:        database,
		extractor: extractor,
		cfg:       cfg,
		tracker:   tracker,
		stopChan:  make(chan struct{}),
	}

	srv.setupTrackerCallbacks()

	// Tool: mimic_save
	saveContextTool := mcp.NewTool("mimic_save",
		mcp.WithDescription("SAVE CRITICAL WORK NOW. Without this, the next session loses ALL context. Use after every bugfix, decision, or pattern discovery. DON'T skip - progress will be lost."),
		mcp.WithString("content", mcp.Required(), mcp.Description("The raw text content, decision, or code snippet to save.")),
		mcp.WithString("topic_key", mcp.Description("Optional topic key to track revisions. Same topic updates existing memory instead of creating new one. Auto-generated from content if not provided.")),
	)
	s.AddTool(saveContextTool, srv.handleSaveContext)

	// Tool: mimic_save_session
	saveSessionSummaryTool := mcp.NewTool("mimic_save_session",
		mcp.WithDescription("SAVE SESSION PROGRESS OR LOSE IT. Call at session end before stopping. This is your ONLY continuity between sessions."),
		mcp.WithString("content", mcp.Required(), mcp.Description("The raw summary or resume of the session to save.")),
	)
	s.AddTool(saveSessionSummaryTool, srv.handleSaveSessionSummary)

	// Tool: mimic_search
	searchMemoryTool := mcp.NewTool("mimic_search",
		mcp.WithDescription("RECALL PAST WORK before starting new tasks. Search early, avoid repeating mistakes and leverage existing solutions."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Search keywords or natural language query.")),
	)
	s.AddTool(searchMemoryTool, srv.handleSearchMemory)

	// Tool: mimic_delete
	deleteMemoryTool := mcp.NewTool("mimic_delete",
		mcp.WithDescription("REMOVE MISTAKEN entries. Use sparingly - deleted memories are gone. Only delete if truly wrong."),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("The integer ID of the memory to delete (obtained from mimic_search).")),
	)
	s.AddTool(deleteMemoryTool, srv.handleDeleteMemory)

	// Tool: mimic_update
	updateMemoryTool := mcp.NewTool("mimic_update",
		mcp.WithDescription("UPDATE importance if something becomes critical. Keep memories accurate and properly prioritized."),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("The integer ID of the memory to update.")),
		mcp.WithString("content", mcp.Description("New content for the memory (optional).")),
		mcp.WithString("tags", mcp.Description("New tags as comma-separated string (optional).")),
		mcp.WithString("category", mcp.Description("New category (optional).")),
		mcp.WithNumber("importance", mcp.Description("New importance score 1-10 (optional).")),
	)
	s.AddTool(updateMemoryTool, srv.handleUpdateMemory)

	// Tool: mimic_get
	getMemoryTool := mcp.NewTool("mimic_get",
		mcp.WithDescription("GET FULL DETAILS of a specific memory. Use to review past decisions and understand context."),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("The integer ID of the memory to retrieve.")),
	)
	s.AddTool(getMemoryTool, srv.handleGetMemory)

	// Tool: mimic_context
	contextTool := mcp.NewTool("mimic_context",
		mcp.WithDescription("LOAD RECENT CONTEXT at session START. This is CRITICAL - without it, you work blind. ALWAYS call this first."),
		mcp.WithNumber("limit", mcp.Description("Maximum number of memories to return (default: 10, max: 50).")),
	)
	s.AddTool(contextTool, srv.handleGetContext)

	// Register prompts for session guidance
	s.AddPrompt(
		mcp.NewPrompt("mimic_session_start", mcp.WithPromptDescription("MANDATORY: Load recent memories at session start")),
		srv.handleSessionStartPrompt,
	)
	s.AddPrompt(
		mcp.NewPrompt("mimic_session_end", mcp.WithPromptDescription("MANDATORY: Save session summary before ending")),
		srv.handleSessionEndPrompt,
	)
	s.AddPrompt(
		mcp.NewPrompt("mimic_protocol", mcp.WithPromptDescription("Complete Mimic Memory Protocol guide")),
		srv.handleMemoryProtocolPrompt,
	)

	return srv
}

func (s *Server) Start() error {
	slog.Info("Starting Mimic MCP server on stdio...")

	if s.cfg.AutoSummarizeEnabled {
		interval := time.Duration(s.cfg.AutoSummarizeIntervalMins) * time.Minute
		s.autoSummarize = time.NewTicker(interval)
		go s.runAutoSummarizeLoop()
		slog.Info("Auto-summarize enabled", "interval_mins", s.cfg.AutoSummarizeIntervalMins)
	}

	return server.ServeStdio(s.mcpServer)
}

func (s *Server) Stop() {
	if s.autoSummarize != nil {
		s.autoSummarize.Stop()
	}
	close(s.stopChan)
}

func (s *Server) setupTrackerCallbacks() {
	s.tracker.SetOnInactive(func(summary string) {
		if s.cfg.AutoSummarizeEnabled && s.extractor != nil {
			s.autoSummarizeContext(summary)
		}
	})

	s.tracker.SetOnReminder(func() {
		slog.Info("Context reminder: agent should save progress")
	})

	s.tracker.SetOnSignificantChanges(func(changes []string) {
		if s.cfg.AutoSaveOnChangesEnabled && s.extractor != nil {
			s.autoCaptureChanges(changes)
		}
	})
}

func (s *Server) runAutoSummarizeLoop() {
	for {
		select {
		case <-s.autoSummarize.C:
			if inactive, summary := s.tracker.CheckInactivity(); inactive {
				if s.cfg.AutoSummarizeEnabled && s.extractor != nil {
					s.autoSummarizeContext(summary)
				}
			}
		case <-s.stopChan:
			return
		}
	}
}

func (s *Server) autoSummarizeContext(activitySummary string) {
	if activitySummary == "" || activitySummary == "No recent activity" {
		return
	}

	slog.Info("Auto-summarizing recent activity...")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	meta, err := s.extractor.GenerateSessionSummary(ctx, activitySummary)
	if err != nil {
		slog.Error("Auto-summarize failed", "error", err)
		return
	}

	tagsStr := strings.Join(meta.Tags, ", ")
	id, _, err := s.db.SaveMemory(
		"Auto-generated session summary: "+activitySummary,
		tagsStr,
		meta.Category,
		meta.Summary,
		meta.Importance,
		nil,
	)
	if err != nil {
		slog.Error("Failed to save auto-summary", "error", err)
		return
	}

	slog.Info("Auto-summary saved", "id", id, "importance", meta.Importance)
}

func (s *Server) autoCaptureChanges(changes []string) {
	if len(changes) == 0 {
		return
	}

	slog.Info("Auto-capturing significant file changes...", "count", len(changes))

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	activityLog := fmt.Sprintf("Files changed: %v\n%s", changes, s.tracker.GetRecentActivitySummary())

	decisions, err := s.extractor.ExtractDecisions(ctx, activityLog)
	if err != nil {
		slog.Error("Passive capture failed", "error", err)
		return
	}

	savedCount := 0
	for _, item := range decisions {
		if item.Decision || len(item.Content) > 20 {
			tags := []string{"auto-captured", "file-change"}
			if item.Decision {
				tags = append(tags, "decision")
			}

			id, _, err := s.db.SaveMemory(
				item.Content,
				strings.Join(tags, ", "),
				"Feature",
				item.Reasoning,
				5,
				nil,
			)
			if err == nil {
				savedCount++
				slog.Debug("Auto-captured decision", "id", id, "content", item.Content[:min(len(item.Content), 50)])
			}
		}
	}

	if savedCount > 0 {
		slog.Info("Passive capture complete", "decisions_saved", savedCount)
	}
}

func (s *Server) GetTrackerStats() (toolCalls, saves, files int, sinceSave time.Duration) {
	return s.tracker.GetStats()
}

func (s *Server) handleSaveContext(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Track this tool call
	if s.tracker != nil {
		args, _ := request.Params.Arguments.(map[string]interface{})
		s.tracker.TrackToolCall("mimic_save", args)
	}

	content, err := request.RequireString("content")
	if err != nil || content == "" {
		return mcp.NewToolResultError("CONTENT REQUIRED: You MUST provide content to save. Without saving, progress is lost."), nil
	}

	// Get optional topic key
	var topicKey *string
	tk := request.GetString("topic_key", "")
	if tk != "" {
		topicKey = &tk
	}

	if s.extractor == nil {
		slog.Error("Cannot save memory: LLM extractor is not configured")
		return mcp.NewToolResultError("MIMIC MISCONFIGURED: Set MIMIC_API_KEY to enable memory. Without API key, saving is disabled."), nil
	}

	slog.Info("Extracting metadata from content via LLM...")
	meta, err := s.extractor.ExtractMetadata(ctx, content, "")
	if err != nil {
		slog.Error("Failed to extract metadata", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to extract metadata: %v", err)), nil
	}

	tagsStr := strings.Join(meta.Tags, ", ")
	id, updated, err := s.db.SaveMemory(content, tagsStr, meta.Category, meta.Summary, meta.Importance, topicKey)
	if err != nil {
		slog.Error("Failed to save memory to database", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Database error: %v", err)), nil
	}

	slog.Info("Memory successfully saved", "id", id, "category", meta.Category, "importance", meta.Importance, "updated", updated)

	var resultMsg string
	if updated {
		resultMsg = fmt.Sprintf("Updated existing memory (topic revision) with ID %d.\nCategory: %s\nTags: %s\nImportance: %d\nSummary: %s%s",
			id, meta.Category, tagsStr, meta.Importance, meta.Summary, criticalReminder)
	} else {
		resultMsg = fmt.Sprintf("Successfully saved to memory with ID %d.\nCategory: %s\nTags: %s\nImportance: %d\nSummary: %s%s",
			id, meta.Category, tagsStr, meta.Importance, meta.Summary, criticalReminder)
	}

	return mcp.NewToolResultText(resultMsg), nil
}

func (s *Server) handleSaveSessionSummary(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Track this tool call
	if s.tracker != nil {
		args, _ := request.Params.Arguments.(map[string]interface{})
		s.tracker.TrackToolCall("mimic_save_session", args)
	}

	content, err := request.RequireString("content")
	if err != nil || content == "" {
		return mcp.NewToolResultError("CONTENT REQUIRED: You MUST provide session summary. Without this, progress between sessions is LOST."), nil
	}

	if s.extractor == nil {
		slog.Error("Cannot save memory: LLM extractor is not configured")
		return mcp.NewToolResultError("COFFER MISCONFIGURED: Set COFFER_API_KEY to enable memory. Session progress cannot be saved."), nil
	}

	slog.Info("Extracting metadata from session summary via LLM...")
	// We force the category as "Session Summary" so the AI doesn't have to guess.
	meta, err := s.extractor.ExtractMetadata(ctx, content, "Session Summary")
	if err != nil {
		slog.Error("Failed to extract metadata", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to extract metadata: %v", err)), nil
	}

	tagsStr := strings.Join(meta.Tags, ", ")
	id, _, err := s.db.SaveMemory(content, tagsStr, meta.Category, meta.Summary, meta.Importance, nil)
	if err != nil {
		slog.Error("Failed to save memory to database", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Database error: %v", err)), nil
	}

	slog.Info("Session memory successfully saved", "id", id, "importance", meta.Importance)

	resultMsg := fmt.Sprintf("Successfully saved session to memory with ID %d.\nTags: %s\nImportance: %d\nSummary: %s%s",
		id, tagsStr, meta.Importance, meta.Summary, criticalReminder)

	return mcp.NewToolResultText(resultMsg), nil
}

func (s *Server) handleSearchMemory(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Track this tool call
	if s.tracker != nil {
		args, _ := request.Params.Arguments.(map[string]interface{})
		s.tracker.TrackToolCall("mimic_search", args)
	}

	queryStr, err := request.RequireString("query")
	if err != nil || queryStr == "" {
		return mcp.NewToolResultError("QUERY REQUIRED: You must provide a search query. Call search_memory to recall past work."), nil
	}

	slog.Info("Searching memory", "query", queryStr)
	results, err := s.db.SearchMemory(queryStr)
	if err != nil {
		slog.Error("Failed to search memory", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Search failed: %v", err)), nil
	}

	if len(results) == 0 {
		return mcp.NewToolResultText("No relevant memory found. Either no memories exist yet, or try a different search term. Consider calling save_context to save important decisions."), nil
	}

	var formattedResults []string
	for _, m := range results {
		res := fmt.Sprintf("ID: %d | Date: %s | Category: %s | Tags: %s | Importance: %d\nSummary: %s\nContent:\n%s\n---",
			m.ID, m.Timestamp, m.Category, m.Tags, m.Importance, m.Summary, m.Content)
		formattedResults = append(formattedResults, res)
	}

	return mcp.NewToolResultText(strings.Join(formattedResults, "\n\n")), nil
}

func (s *Server) handleDeleteMemory(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	idFloat, err := request.RequireFloat("id")
	if err != nil {
		return mcp.NewToolResultError("INVALID ID: You must provide a valid memory ID. Use search_memory to find the correct ID."), nil
	}
	id := int64(idFloat)

	slog.Info("Attempting to soft-delete memory", "id", id)
	err = s.db.SoftDeleteMemory(id)
	if err != nil {
		slog.Warn("Failed to delete memory", "id", id, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Delete failed: %v. Ensure the memory ID exists.", err)), nil
	}

	slog.Info("Successfully soft-deleted memory", "id", id)
	return mcp.NewToolResultText(fmt.Sprintf("Successfully deleted memory with ID %d. It will no longer appear in searches. NOTE: Deleted memories cannot be recovered.", id)), nil
}

func (s *Server) handleUpdateMemory(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	idFloat, err := request.RequireFloat("id")
	if err != nil {
		return mcp.NewToolResultError("INVALID ID: You must provide a valid memory ID. Use mimic_get to check the memory exists."), nil
	}
	id := int64(idFloat)

	var content, tags, category *string
	var importance *int

	args, _ := request.Params.Arguments.(map[string]interface{})
	if c, ok := args["content"].(string); ok && c != "" {
		content = &c
	}
	if t, ok := args["tags"].(string); ok && t != "" {
		tags = &t
	}
	if cat, ok := args["category"].(string); ok && cat != "" {
		category = &cat
	}
	if imp, ok := args["importance"].(float64); ok {
		impInt := int(imp)
		if impInt >= 1 && impInt <= 10 {
			importance = &impInt
		}
	}

	if content == nil && tags == nil && category == nil && importance == nil {
		return mcp.NewToolResultError("NO FIELDS PROVIDED: You must update at least one field (content, tags, category, or importance). Use this to keep memories accurate and properly prioritized."), nil
	}

	slog.Info("Updating memory", "id", id)
	err = s.db.UpdateMemory(id, content, tags, category, importance)
	if err != nil {
		slog.Warn("Failed to update memory", "id", id, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Update failed: %v. The memory may not exist.", err)), nil
	}

	slog.Info("Successfully updated memory", "id", id)
	return mcp.NewToolResultText(fmt.Sprintf("Successfully updated memory with ID %d. Keep memories accurate - they form your project's institutional knowledge.", id)), nil
}

func (s *Server) handleGetMemory(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	idFloat, err := request.RequireFloat("id")
	if err != nil {
		return mcp.NewToolResultError("INVALID ID: You must provide a valid memory ID. Use search_memory to find the ID."), nil
	}
	id := int64(idFloat)

	slog.Info("Retrieving memory", "id", id)
	memory, err := s.db.GetMemory(id)
	if err != nil {
		slog.Warn("Failed to get memory", "id", id, "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Memory not found with ID %d. Use search_memory to find existing memories.", id)), nil
	}

	result := fmt.Sprintf("ID: %d | Date: %s | Category: %s | Tags: %s | Importance: %d\nSummary: %s\nContent:\n%s",
		memory.ID, memory.Timestamp, memory.Category, memory.Tags, memory.Importance, memory.Summary, memory.Content)

	return mcp.NewToolResultText(result), nil
}

func (s *Server) handleGetContext(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Track this tool call
	if s.tracker != nil {
		args, _ := request.Params.Arguments.(map[string]interface{})
		s.tracker.TrackToolCall("mimic_context", args)
	}

	limit := 10
	args, _ := request.Params.Arguments.(map[string]interface{})
	if l, ok := args["limit"].(float64); ok {
		limit = int(l)
	}

	slog.Info("Getting recent memories for context", "limit", limit)
	memories, err := s.db.GetRecentMemories(limit)
	if err != nil {
		slog.Warn("Failed to get context", "error", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get context: %v", err)), nil
	}

	if len(memories) == 0 {
		return mcp.NewToolResultText("No memories found. This is a FRESH START - you have no saved context yet.\n\nIMPORTANT: You MUST save important work with save_context to prevent losing progress in future sessions.\n\nStart by working normally, and remember to call save_context after significant decisions or bugfixes." + criticalReminder), nil
	}

	// Group memories by date
	dateGroups := make(map[string][]db.Memory)
	var dates []string
	today := time.Now().Format("2006-01-02")

	for _, m := range memories {
		// Parse timestamp - format is "2026-03-20T14:04:33Z"
		memDate := m.Timestamp
		if len(memDate) >= 10 {
			memDate = memDate[:10]
		}

		if _, exists := dateGroups[memDate]; !exists {
			dates = append(dates, memDate)
		}
		dateGroups[memDate] = append(dateGroups[memDate], m)
	}

	// Build formatted output
	var output strings.Builder
	output.WriteString("## Recent Memories\n\n")

	// Print today first if it exists, then other dates
	printedToday := false
	for _, date := range dates {
		if date == today && !printedToday {
			output.WriteString("### Today\n")
			printedToday = true
		} else if date == today {
			continue // Already printed
		} else {
			// Format date for display
			t, err := time.Parse("2006-01-02", date)
			if err == nil {
				output.WriteString(fmt.Sprintf("### %s\n", t.Format("January 2, 2006")))
			} else {
				output.WriteString(fmt.Sprintf("### %s\n", date))
			}
		}

		for _, m := range dateGroups[date] {
			// Extract time from timestamp
			timeStr := ""
			if len(m.Timestamp) >= 19 {
				t, err := time.Parse("2006-01-02T15:04:05Z", m.Timestamp)
				if err == nil {
					timeStr = t.Format("15:04")
				}
			}

			// Format importance stars
			stars := strings.Repeat("★", m.Importance/2) + strings.Repeat("☆", 5-m.Importance/2)

			// Build entry
			entry := fmt.Sprintf("- **[%s] %s** %s | %s\n  %s",
				m.Category, m.Summary, stars, timeStr, m.Tags)
			output.WriteString(entry)
			output.WriteString("\n")
		}
		output.WriteString("\n")
	}

	// Check if reminder is needed
	reminder := ""
	if s.tracker != nil && s.tracker.ShouldRemindToSave() {
		stats, _, _, _ := s.tracker.GetStats()
		reminder = fmt.Sprintf("\n\n---\n**REMINDER:** You've made %d tool calls since your last save. Consider calling mimic_save to preserve your progress.\n", stats)
	}

	return mcp.NewToolResultText(output.String() + reminder), nil
}

func (s *Server) handleSessionStartPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Messages: []mcp.PromptMessage{
			{
				Role:    mcp.RoleUser,
				Content: mcp.NewTextContent(sessionStartPrompt),
			},
		},
	}, nil
}

func (s *Server) handleSessionEndPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Messages: []mcp.PromptMessage{
			{
				Role:    mcp.RoleUser,
				Content: mcp.NewTextContent(sessionEndPrompt),
			},
		},
	}, nil
}

func (s *Server) handleMemoryProtocolPrompt(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Messages: []mcp.PromptMessage{
			{
				Role:    mcp.RoleUser,
				Content: mcp.NewTextContent(memoryProtocolPrompt),
			},
		},
	}, nil
}
