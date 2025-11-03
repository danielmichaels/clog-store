package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	// Create temp directory for test database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	st, err := New(dbPath)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	defer st.Close()

	// Verify database was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("Database file was not created")
	}

	// Verify connection works
	if err := st.Ping(); err != nil {
		t.Errorf("Ping() failed: %v", err)
	}
}

func TestInsertEvent(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	st, err := New(dbPath)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	defer st.Close()

	t.Run("insert event with all fields", func(t *testing.T) {
		sessionID := "test-session-123"
		userPrompt := "Add logging to the API"
		state := "in_progress"
		taskNum := "1/5"

		event := EventMessage{
			Event:      "claude.tasks.started",
			Timestamp:  time.Now().UTC(),
			SessionID:  &sessionID,
			Message:    "Adding structured logging",
			UserPrompt: &userPrompt,
			State:      &state,
			TaskNum:    &taskNum,
		}

		if err := st.InsertEvent(event); err != nil {
			t.Errorf("InsertEvent() failed: %v", err)
		}
	})

	t.Run("insert event with required fields only", func(t *testing.T) {
		event := EventMessage{
			Event:     "claude.session.started",
			Timestamp: time.Now().UTC(),
			Message:   "Session started",
		}

		if err := st.InsertEvent(event); err != nil {
			t.Errorf("InsertEvent() failed: %v", err)
		}
	})

	t.Run("query events", func(t *testing.T) {
		ctx := context.Background()
		events, err := st.Queries().GetRecentEvents(ctx, 10)
		if err != nil {
			t.Fatalf("GetRecentEvents() failed: %v", err)
		}

		if len(events) == 0 {
			t.Error("Expected at least one event")
		}
	})
}

func TestPing(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	st, err := New(dbPath)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	if err := st.Ping(); err != nil {
		t.Errorf("Ping() failed: %v", err)
	}

	// Close and ping again
	st.Close()
	if err := st.Ping(); err == nil {
		t.Error("Expected Ping() to fail after Close()")
	}
}
