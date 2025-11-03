package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/danielmichaels/clog-store/internal/db"
)

// Store provides high-level database operations
type Store struct {
	db      *sql.DB
	queries *db.Queries
}

// EventMessage represents a message from NATS
type EventMessage struct {
	Event        string    `json:"event"`
	Timestamp    time.Time `json:"timestamp"`
	SessionID    *string   `json:"session_id,omitempty"`
	Message      string    `json:"message"`
	UserPrompt   *string   `json:"user_prompt,omitempty"`
	ResponseText *string   `json:"response_text,omitempty"`
	ToolName     *string   `json:"tool_name,omitempty"`
	State        *string   `json:"state,omitempty"`
	TaskNum      *string   `json:"task_num,omitempty"`
}

// New creates a new Store instance with the database at the given path
func New(dbPath string) (*Store, error) {
	// Ensure the directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database with modernc.org/sqlite (pure Go, no CGO required)
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable WAL mode for better concurrency
	if _, err := database.Exec("PRAGMA journal_mode=WAL"); err != nil {
		database.Close()
		return nil, fmt.Errorf("failed to enable WAL mode: %w", err)
	}

	// Create tables if they don't exist
	if err := initSchema(database); err != nil {
		database.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	queries := db.New(database)

	return &Store{
		db:      database,
		queries: queries,
	}, nil
}

// initSchema creates the database schema if it doesn't exist
func initSchema(database *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		event TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		session_id TEXT,
		message TEXT NOT NULL,
		user_prompt TEXT,
		response_text TEXT,
		tool_name TEXT,
		state TEXT,
		task_num TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_session_id ON events(session_id);
	CREATE INDEX IF NOT EXISTS idx_timestamp ON events(timestamp);
	CREATE INDEX IF NOT EXISTS idx_event ON events(event);
	CREATE INDEX IF NOT EXISTS idx_state ON events(state);
	CREATE INDEX IF NOT EXISTS idx_tool_name ON events(tool_name);
	`

	if _, err := database.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// InsertEvent inserts an event message into the database
func (s *Store) InsertEvent(event EventMessage) error {
	params := db.CreateEventParams{
		Event:     event.Event,
		Timestamp: event.Timestamp,
		Message:   event.Message,
	}

	// Handle optional fields
	if event.SessionID != nil {
		params.SessionID = sql.NullString{String: *event.SessionID, Valid: true}
	}
	if event.UserPrompt != nil {
		params.UserPrompt = sql.NullString{String: *event.UserPrompt, Valid: true}
	}
	if event.ResponseText != nil {
		params.ResponseText = sql.NullString{String: *event.ResponseText, Valid: true}
	}
	if event.ToolName != nil {
		params.ToolName = sql.NullString{String: *event.ToolName, Valid: true}
	}
	if event.State != nil {
		params.State = sql.NullString{String: *event.State, Valid: true}
	}
	if event.TaskNum != nil {
		params.TaskNum = sql.NullString{String: *event.TaskNum, Valid: true}
	}

	ctx := context.Background()
	_, err := s.queries.CreateEvent(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}

// Ping checks if the database is accessible
func (s *Store) Ping() error {
	return s.db.Ping()
}

// Close closes the database connection
func (s *Store) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// DB returns the underlying database connection for queries
func (s *Store) DB() *sql.DB {
	return s.db
}

// Queries returns the sqlc queries instance
func (s *Store) Queries() *db.Queries {
	return s.queries
}
