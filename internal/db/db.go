package db

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn             *sql.DB
	dedupeWindowMins int
}

type Memory struct {
	ID         int64
	Content    string
	Tags       string
	Category   string
	Summary    string
	Importance int
	Timestamp  string
	IsDeleted  bool
}

// NewDB initializes the SQLite connection and schema.
func NewDB(dbPath string, dedupeWindowMins int) (*DB, error) {
	// Create directories if global path is used
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory for database: %w", err)
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := initSchema(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &DB{conn: conn, dedupeWindowMins: dedupeWindowMins}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func initSchema(conn *sql.DB) error {
	schema := `
	-- Core Table
	CREATE TABLE IF NOT EXISTS memories (
		id INTEGER PRIMARY KEY,
		content_hash TEXT UNIQUE,
		normalized_hash TEXT,
		content TEXT,
		tags TEXT,
		category TEXT,
		importance INTEGER,
		summary TEXT,
		topic_key TEXT,
		revision_count INTEGER DEFAULT 1,
		duplicate_count INTEGER DEFAULT 1,
		last_seen_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		is_deleted BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- FTS5 Search Index (Contentless)
	CREATE VIRTUAL TABLE IF NOT EXISTS memories_fts USING fts5(
		content,
		tags,
		category,
		content='memories',
		content_rowid='id'
	);

	-- Triggers for FTS Auto-Sync and Soft Deletes
	CREATE TRIGGER IF NOT EXISTS memories_ai AFTER INSERT ON memories
	BEGIN
		INSERT INTO memories_fts(rowid, content, tags, category)
		SELECT new.id, new.content, new.tags, new.category
		WHERE new.is_deleted = 0;
	END;

	CREATE TRIGGER IF NOT EXISTS memories_au AFTER UPDATE ON memories
	BEGIN
		DELETE FROM memories_fts WHERE rowid = old.id;
		INSERT INTO memories_fts(rowid, content, tags, category)
		SELECT new.id, new.content, new.tags, new.category
		WHERE new.is_deleted = 0;
	END;

	CREATE TRIGGER IF NOT EXISTS memories_ad AFTER DELETE ON memories
	BEGIN
		DELETE FROM memories_fts WHERE rowid = old.id;
	END;
	`
	_, err := conn.Exec(schema)
	if err != nil {
		return err
	}

	// Migration: add new columns if they don't exist
	return migrateSchema(conn)
}

func addColumnIfNotExists(conn *sql.DB, table, column, definition string) error {
	// Check if column exists using PRAGMA
	var exists int
	err := conn.QueryRow("SELECT COUNT(*) FROM pragma_table_info('memories') WHERE name = ?", column).Scan(&exists)
	if err == nil && exists > 0 {
		return nil // Column already exists
	}
	// SQLite doesn't support non-constant defaults in ALTER TABLE ADD COLUMN
	// Add bare column first, then update defaults separately
	_, err = conn.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", table, column))
	if err != nil {
		return err
	}

	// Set default values after column is added
	switch column {
	case "duplicate_count":
		conn.Exec("UPDATE memories SET duplicate_count = 1 WHERE duplicate_count IS NULL OR duplicate_count = 0")
	case "last_seen_at":
		conn.Exec("UPDATE memories SET last_seen_at = CURRENT_TIMESTAMP WHERE last_seen_at IS NULL")
	case "revision_count":
		conn.Exec("UPDATE memories SET revision_count = 1 WHERE revision_count IS NULL OR revision_count = 0")
	}

	return nil
}

func migrateSchema(conn *sql.DB) error {
	if err := addColumnIfNotExists(conn, "memories", "normalized_hash", "TEXT"); err != nil {
		slog.Error("Failed to add normalized_hash column", "error", err)
	}
	if err := addColumnIfNotExists(conn, "memories", "duplicate_count", "INTEGER"); err != nil {
		slog.Error("Failed to add duplicate_count column", "error", err)
	}
	if err := addColumnIfNotExists(conn, "memories", "last_seen_at", "DATETIME"); err != nil {
		slog.Error("Failed to add last_seen_at column", "error", err)
	}
	if err := addColumnIfNotExists(conn, "memories", "topic_key", "TEXT"); err != nil {
		slog.Error("Failed to add topic_key column", "error", err)
	}
	if err := addColumnIfNotExists(conn, "memories", "revision_count", "INTEGER"); err != nil {
		slog.Error("Failed to add revision_count column", "error", err)
	}

	// Add indexes only after columns exist
	if err := addIndexIfNotExists(conn, "idx_memories_normalized_hash", "CREATE INDEX IF NOT EXISTS idx_memories_normalized_hash ON memories(normalized_hash)"); err != nil {
		slog.Error("Failed to create normalized_hash index", "error", err)
	}
	if err := addIndexIfNotExists(conn, "idx_memories_created_at", "CREATE INDEX IF NOT EXISTS idx_memories_created_at ON memories(created_at DESC)"); err != nil {
		slog.Error("Failed to create created_at index", "error", err)
	}
	if err := addIndexIfNotExists(conn, "idx_memories_topic_key", "CREATE INDEX IF NOT EXISTS idx_memories_topic_key ON memories(topic_key)"); err != nil {
		slog.Error("Failed to create topic_key index", "error", err)
	}

	return nil
}

func addIndexIfNotExists(conn *sql.DB, indexName, createSQL string) error {
	var exists int
	err := conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?", indexName).Scan(&exists)
	if err == nil && exists > 0 {
		return nil // Index already exists
	}
	_, err = conn.Exec(createSQL)
	return err
}

func hashContent(content string) string {
	h := sha256.New()
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))
}

func normalizeForDedup(content string) string {
	// Normalize: lowercase, trim whitespace, collapse multiple spaces
	normalized := strings.ToLower(strings.TrimSpace(content))
	normalized = strings.Join(strings.Fields(normalized), " ")
	return normalized
}

func hashNormalized(normalized string) string {
	h := sha256.New()
	h.Write([]byte(normalized))
	return hex.EncodeToString(h.Sum(nil))
}

func slugify(text string) string {
	// Take first 5 words, lowercase, replace spaces/hyphens with dashes
	words := strings.Fields(text)
	if len(words) > 5 {
		words = words[:5]
	}
	slug := strings.ToLower(strings.Join(words, " "))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	// Remove non-alphanumeric characters except dashes
	var result strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// SaveMemory handles insertion with deduplication and topic key support.
func (db *DB) SaveMemory(content, tags, category, summary string, importance int, topicKey *string) (int64, bool, error) {
	hash := hashContent(content)
	normalized := normalizeForDedup(content)
	normHash := hashNormalized(normalized)

	// Auto-generate topic key if not provided
	if topicKey == nil || *topicKey == "" {
		generated := slugify(content)
		topicKey = &generated
	}

	// Check for topic key match first (most specific)
	if *topicKey != "" {
		var topicID int64
		var topicRevisionCount int
		err := db.conn.QueryRow(`
			SELECT id, COALESCE(revision_count, 1) FROM memories 
			WHERE topic_key = ? AND is_deleted = 0
			ORDER BY created_at DESC
			LIMIT 1
		`, *topicKey).Scan(&topicID, &topicRevisionCount)

		if err == nil {
			// Topic key match found - update existing memory
			slog.Info("Topic key match found. Updating existing memory.", "id", topicID, "topic_key", *topicKey)
			_, updateErr := db.conn.Exec(`
				UPDATE memories 
				SET content = ?,
				    tags = ?,
				    category = ?,
				    summary = ?,
				    importance = MAX(importance, ?),
				    revision_count = revision_count + 1,
				    last_seen_at = CURRENT_TIMESTAMP,
				    is_deleted = 0
				WHERE id = ?`, content, tags, category, summary, importance, topicID)
			return topicID, true, updateErr // true = updated
		}
	}

	// Check for exact content match (legacy support)
	var existingID int64
	err := db.conn.QueryRow("SELECT id FROM memories WHERE content_hash = ? AND is_deleted = 0", hash).Scan(&existingID)

	if err == nil {
		// Exact match found - update last_seen and increment duplicate count
		slog.Info("Exact content match found. Updating duplicate count and timestamp.", "id", existingID)
		_, updateErr := db.conn.Exec(`
			UPDATE memories 
			SET last_seen_at = CURRENT_TIMESTAMP,
			    duplicate_count = duplicate_count + 1,
			    importance = MAX(importance, ?),
			    is_deleted = 0
			WHERE id = ?`, importance, existingID)
		return existingID, false, updateErr // false = not a topic update
	}

	// Check for normalized match within deduplication window
	if db.dedupeWindowMins > 0 {
		var windowID int64
		err := db.conn.QueryRow(`
			SELECT id FROM memories 
			WHERE normalized_hash = ? 
			  AND is_deleted = 0
			  AND datetime(created_at) >= datetime('now', '-' || ? || ' minutes')
			ORDER BY created_at DESC
			LIMIT 1
		`, normHash, db.dedupeWindowMins).Scan(&windowID)

		if err == nil {
			// Normalized match within window - treat as duplicate
			slog.Info("Normalized content match within dedupe window. Incrementing duplicate count.", "id", windowID)
			_, updateErr := db.conn.Exec(`
				UPDATE memories 
				SET last_seen_at = CURRENT_TIMESTAMP,
				    duplicate_count = duplicate_count + 1,
				    importance = MAX(importance, ?)
				WHERE id = ?`, importance, windowID)
			return windowID, false, updateErr
		}
	}

	// Insert new memory
	res, err := db.conn.Exec(`
		INSERT INTO memories (content_hash, normalized_hash, content, tags, category, summary, topic_key, importance, duplicate_count, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, CURRENT_TIMESTAMP)
	`, hash, normHash, content, tags, category, summary, *topicKey, importance)

	if err != nil {
		return 0, false, fmt.Errorf("failed to insert memory: %w", err)
	}

	newID, _ := res.LastInsertId()
	slog.Info("New memory saved.", "id", newID)
	return newID, false, nil // false = new insert
}

// SearchMemory uses FTS5 BM25 matching with fallback to LIKE search.
func (db *DB) SearchMemory(query string) ([]Memory, error) {
	// Escape quotes to prevent FTS5 syntax errors
	safeQuery := strings.ReplaceAll(query, "\"", "\"\"")
	// Convert spaces to OR for natural language matching (matches ANY word)
	ftsQuery := strings.Join(strings.Fields(safeQuery), " OR ")

	ftsQ := `
		SELECT m.id, m.content, m.tags, m.category, m.summary, m.importance, m.created_at
		FROM memories m
		JOIN memories_fts f ON m.id = f.rowid
		WHERE memories_fts MATCH ?
		ORDER BY bm25(memories_fts)
		LIMIT 10
	`

	rows, err := db.conn.Query(ftsQ, ftsQuery)
	if err != nil {
		slog.Warn("FTS search failed, trying fallback", "error", err)
	} else {
		defer rows.Close()
		results := db.scanMemories(rows)
		if len(results) > 0 {
			return results, nil
		}
	}

	// Option C: Fallback to LIKE search on full content/tags/summary
	likeQ := `
		SELECT id, content, tags, category, summary, importance, created_at
		FROM memories
		WHERE is_deleted = 0
		AND (
			content LIKE ? OR
			tags LIKE ? OR
			summary LIKE ? OR
			category LIKE ?
		)
		ORDER BY importance DESC, created_at DESC
		LIMIT 5
	`
	likePattern := "%" + safeQuery + "%"
	rows2, err := db.conn.Query(likeQ, likePattern, likePattern, likePattern, likePattern)
	if err != nil {
		return nil, fmt.Errorf("like search failed: %w", err)
	}
	defer rows2.Close()

	return db.scanMemories(rows2), nil
}

func (db *DB) scanMemories(rows *sql.Rows) []Memory {
	var results []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.Content, &m.Tags, &m.Category, &m.Summary, &m.Importance, &m.Timestamp); err != nil {
			slog.Error("Failed to scan memory row", "error", err)
			continue
		}
		results = append(results, m)
	}
	return results
}

// SoftDeleteMemory sets is_deleted to 1, trigger automatically removes from FTS index.
func (db *DB) SoftDeleteMemory(id int64) error {
	res, err := db.conn.Exec("UPDATE memories SET is_deleted = 1 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to update database: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("no active memory found with ID %d", id)
	}
	return nil
}

// ListDeletedMemories retrieves soft-deleted items for human review.
func (db *DB) ListDeletedMemories() ([]Memory, error) {
	rows, err := db.conn.Query("SELECT id, content, tags, category, summary, importance, created_at FROM memories WHERE is_deleted = 1 ORDER BY created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("failed to query deleted memories: %w", err)
	}
	defer rows.Close()

	var results []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.Content, &m.Tags, &m.Category, &m.Summary, &m.Importance, &m.Timestamp); err != nil {
			continue
		}
		results = append(results, m)
	}
	return results, nil
}

// RestoreMemory sets is_deleted to 0.
func (db *DB) RestoreMemory(id int64) error {
	res, err := db.conn.Exec("UPDATE memories SET is_deleted = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to restore memory: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("no deleted memory found with ID %d", id)
	}
	return nil
}

// Purge permanently deletes softly deleted memories.
func (db *DB) Purge() (int64, error) {
	res, err := db.conn.Exec("DELETE FROM memories WHERE is_deleted = 1")
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetMemory retrieves a single memory by ID.
func (db *DB) GetMemory(id int64) (*Memory, error) {
	var m Memory
	err := db.conn.QueryRow(`
		SELECT id, content, tags, category, summary, importance, created_at
		FROM memories
		WHERE id = ? AND is_deleted = 0
	`, id).Scan(&m.ID, &m.Content, &m.Tags, &m.Category, &m.Summary, &m.Importance, &m.Timestamp)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("memory with ID %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get memory: %w", err)
	}

	return &m, nil
}

// UpdateMemory updates specified fields of an existing memory.
func (db *DB) UpdateMemory(id int64, content, tags, category *string, importance *int) error {
	if content == nil && tags == nil && category == nil && importance == nil {
		return fmt.Errorf("no fields to update")
	}

	var setClauses []string
	var args []interface{}

	if content != nil {
		setClauses = append(setClauses, "content = ?")
		args = append(args, *content)
	}
	if tags != nil {
		setClauses = append(setClauses, "tags = ?")
		args = append(args, *tags)
	}
	if category != nil {
		setClauses = append(setClauses, "category = ?")
		args = append(args, *category)
	}
	if importance != nil {
		setClauses = append(setClauses, "importance = ?")
		args = append(args, *importance)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE memories SET %s WHERE id = ? AND is_deleted = 0", strings.Join(setClauses, ", "))

	res, err := db.conn.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update memory: %w", err)
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("memory with ID %d not found or already deleted", id)
	}

	return nil
}

// GetRecentMemories retrieves the most recent memories for session continuity.
func (db *DB) GetRecentMemories(limit int) ([]Memory, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	rows, err := db.conn.Query(`
		SELECT id, content, tags, category, summary, importance, created_at
		FROM memories
		WHERE is_deleted = 0
		ORDER BY created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent memories: %w", err)
	}
	defer rows.Close()

	var results []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.Content, &m.Tags, &m.Category, &m.Summary, &m.Importance, &m.Timestamp); err != nil {
			slog.Error("Failed to scan recent memory row", "error", err)
			continue
		}
		results = append(results, m)
	}

	if results == nil {
		results = []Memory{}
	}

	return results, nil
}
