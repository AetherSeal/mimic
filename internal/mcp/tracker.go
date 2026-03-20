package mcp

import (
	"log/slog"
	"strings"
	"sync"
	"time"
)

type ToolCall struct {
	ToolName     string
	Args         map[string]interface{}
	CalledAt     time.Time
	FileEdits    int
	FilesTouched []string
}

type ActivityTracker struct {
	mu           sync.RWMutex
	toolCalls    []ToolCall
	lastSaveCall time.Time
	lastActivity time.Time
	saveCount    int
	fileChanges  []string

	cfg                  *trackerConfig
	onInactive           func(summary string)
	onReminder           func()
	onSignificantChanges func(changes []string)
}

type trackerConfig struct {
	inactivityThreshold         time.Duration
	saveReminderThreshold       int
	significantChangesThreshold int
	autoSaveEnabled             bool
}

func NewActivityTracker(inactivityMins, reminderThreshold, changesThreshold int) *ActivityTracker {
	return &ActivityTracker{
		toolCalls:    make([]ToolCall, 0),
		lastActivity: time.Now(),
		lastSaveCall: time.Now(),
		cfg: &trackerConfig{
			inactivityThreshold:         time.Duration(inactivityMins) * time.Minute,
			saveReminderThreshold:       reminderThreshold,
			significantChangesThreshold: changesThreshold,
			autoSaveEnabled:             true,
		},
	}
}

func (t *ActivityTracker) SetOnInactive(fn func(summary string)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onInactive = fn
}

func (t *ActivityTracker) SetOnReminder(fn func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onReminder = fn
}

func (t *ActivityTracker) SetOnSignificantChanges(fn func(changes []string)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onSignificantChanges = fn
}

func (t *ActivityTracker) SetAutoSaveEnabled(enabled bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cfg.autoSaveEnabled = enabled
}

func (t *ActivityTracker) TrackToolCall(toolName string, args map[string]interface{}) {
	t.mu.Lock()
	defer t.mu.Unlock()

	call := ToolCall{
		ToolName: toolName,
		Args:     args,
		CalledAt: time.Now(),
	}

	if t.isFileEdit(toolName, args) {
		call.FileEdits = 1
		files := t.extractFiles(toolName, args)
		call.FilesTouched = files
		t.fileChanges = append(t.fileChanges, files...)
	}

	t.toolCalls = append(t.toolCalls, call)
	t.lastActivity = time.Now()

	if toolName == "mimic_save" || toolName == "mimic_save_session" {
		t.lastSaveCall = time.Now()
		t.saveCount = 0
		t.fileChanges = nil
		slog.Debug("Save detected, resetting counters", "tool", toolName)
	} else {
		t.saveCount++
		slog.Debug("Tool call tracked", "tool", toolName, "saveCount", t.saveCount)
	}
}

func (t *ActivityTracker) isFileEdit(toolName string, args map[string]interface{}) bool {
	fileEditingTools := []string{
		"edit", "write", "create", "multi-edit",
		"read", "bash", "str_replace_editor", "Task",
	}

	for _, tool := range fileEditingTools {
		if strings.Contains(strings.ToLower(toolName), tool) {
			return true
		}
	}
	return false
}

func (t *ActivityTracker) extractFiles(toolName string, args map[string]interface{}) []string {
	var files []string

	if filePath, ok := args["file_path"].(string); ok && filePath != "" {
		files = append(files, filePath)
	}
	if filePath, ok := args["filePath"].(string); ok && filePath != "" {
		files = append(files, filePath)
	}
	if path, ok := args["path"].(string); ok && path != "" && strings.Contains(path, "/") {
		files = append(files, path)
	}

	return files
}

func (t *ActivityTracker) GetRecentActivitySummary() string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if len(t.toolCalls) == 0 {
		return "No recent activity"
	}

	var summary strings.Builder
	summary.WriteString("Recent activity:\n")

	for i, call := range t.toolCalls {
		if i >= 20 {
			summary.WriteString("... and more\n")
			break
		}

		var details []string
		details = append(details, call.ToolName)

		if len(call.FilesTouched) > 0 {
			details = append(details, "files:", strings.Join(call.FilesTouched, ", "))
		}

		summary.WriteString("- " + strings.Join(details, " ") + "\n")
	}

	return summary.String()
}

func (t *ActivityTracker) ShouldRemindToSave() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.saveCount >= t.cfg.saveReminderThreshold
}

func (t *ActivityTracker) HasSignificantFileChanges() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return len(t.fileChanges) >= t.cfg.significantChangesThreshold
}

func (t *ActivityTracker) GetSignificantChanges() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.fileChanges
}

func (t *ActivityTracker) CheckInactivity() (bool, string) {
	t.mu.RLock()
	elapsed := time.Since(t.lastActivity)
	sinceLastSave := time.Since(t.lastSaveCall)
	summary := t.GetRecentActivitySummary()
	t.mu.RUnlock()

	if elapsed >= t.cfg.inactivityThreshold && sinceLastSave > 10*time.Minute {
		slog.Info("Inactivity detected, triggering auto-summarize", "elapsed", elapsed)
		return true, summary
	}

	return false, ""
}

func (t *ActivityTracker) ResetForNewSession() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.toolCalls = nil
	t.lastSaveCall = time.Now()
	t.lastActivity = time.Now()
	t.saveCount = 0
	t.fileChanges = nil
}

func (t *ActivityTracker) GetStats() (toolCalls, saveCount, fileChanges int, sinceLastSave time.Duration) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return len(t.toolCalls), t.saveCount, len(t.fileChanges), time.Since(t.lastSaveCall)
}
