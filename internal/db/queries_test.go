package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE notebooks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			alias TEXT NOT NULL UNIQUE,
			path TEXT NOT NULL,
			is_current BOOLEAN DEFAULT FALSE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create notebooks table: %v", err)
	}

	cleanup := func() {
		db.Close()
	}

	return db, cleanup
}

func TestCreateNotebook(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	tests := []struct {
		name      string
		alias     string
		path      string
		wantError bool
	}{
		{
			name:      "first notebook should be current",
			alias:     "first",
			path:      "/path/to/first",
			wantError: false,
		},
		{
			name:      "second notebook should not be current",
			alias:     "second",
			path:      "/path/to/second",
			wantError: false,
		},
		{
			name:      "duplicate alias should fail",
			alias:     "first",
			path:      "/different/path",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := queries.CreateNotebook(tt.alias, tt.path)
			if (err != nil) != tt.wantError {
				t.Errorf("CreateNotebook() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}

	// Check first notebook is current
	notebook, err := queries.GetNotebookByAlias("first")
	if err != nil {
		t.Fatalf("Failed to get first notebook: %v", err)
	}
	if !notebook.IsCurrent {
		t.Error("First notebook should be current")
	}

	// Check second notebook is not current
	notebook, err = queries.GetNotebookByAlias("second")
	if err != nil {
		t.Fatalf("Failed to get second notebook: %v", err)
	}
	if notebook.IsCurrent {
		t.Error("Second notebook should not be current")
	}
}

func TestGetNotebookByAlias(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Create a test notebook
	err := queries.CreateNotebook("test", "/test/path")
	if err != nil {
		t.Fatalf("Failed to create test notebook: %v", err)
	}

	tests := []struct {
		name      string
		alias     string
		wantNil   bool
		wantError bool
	}{
		{
			name:      "existing notebook",
			alias:     "test",
			wantNil:   false,
			wantError: false,
		},
		{
			name:      "non-existing notebook",
			alias:     "nonexistent",
			wantNil:   true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notebook, err := queries.GetNotebookByAlias(tt.alias)
			if (err != nil) != tt.wantError {
				t.Errorf("GetNotebookByAlias() error = %v, wantError %v", err, tt.wantError)
			}
			if (notebook == nil) != tt.wantNil {
				t.Errorf("GetNotebookByAlias() notebook = %v, wantNil %v", notebook, tt.wantNil)
			}
			if notebook != nil && notebook.Alias != tt.alias {
				t.Errorf("GetNotebookByAlias() alias = %v, want %v", notebook.Alias, tt.alias)
			}
		})
	}
}

func TestListNotebooks(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Test empty list
	notebooks, err := queries.ListNotebooks()
	if err != nil {
		t.Fatalf("ListNotebooks() failed: %v", err)
	}
	if len(notebooks) != 0 {
		t.Errorf("Expected empty list, got %d notebooks", len(notebooks))
	}

	// Create test notebooks
	testNotebooks := []struct {
		alias string
		path  string
	}{
		{"first", "/path/to/first"},
		{"second", "/path/to/second"},
		{"third", "/path/to/third"},
	}

	for _, nb := range testNotebooks {
		err := queries.CreateNotebook(nb.alias, nb.path)
		if err != nil {
			t.Fatalf("Failed to create notebook %s: %v", nb.alias, err)
		}
		// Add small delay to ensure different created_at times
		time.Sleep(1 * time.Millisecond)
	}

	// Test populated list
	notebooks, err = queries.ListNotebooks()
	if err != nil {
		t.Fatalf("ListNotebooks() failed: %v", err)
	}
	if len(notebooks) != 3 {
		t.Errorf("Expected 3 notebooks, got %d", len(notebooks))
	}
}

func TestDeleteNotebook(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Create a test notebook
	err := queries.CreateNotebook("test", "/test/path")
	if err != nil {
		t.Fatalf("Failed to create test notebook: %v", err)
	}

	tests := []struct {
		name      string
		alias     string
		wantError bool
	}{
		{
			name:      "delete existing notebook",
			alias:     "test",
			wantError: false,
		},
		{
			name:      "delete non-existing notebook",
			alias:     "nonexistent",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := queries.DeleteNotebook(tt.alias)
			if (err != nil) != tt.wantError {
				t.Errorf("DeleteNotebook() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}

	// Verify notebook was actually deleted
	notebook, err := queries.GetNotebookByAlias("test")
	if err != nil {
		t.Fatalf("Failed to check if notebook was deleted: %v", err)
	}
	if notebook != nil {
		t.Error("Notebook should have been deleted")
	}
}

func TestPurgeNotebooks(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Create temporary directory structure
	tempDir := t.TempDir()
	
	// Create notebooks with different states
	validPath := filepath.Join(tempDir, "valid")
	invalidPath := filepath.Join(tempDir, "invalid")
	
	err := os.MkdirAll(validPath, 0755)
	if err != nil {
		t.Fatalf("Failed to create valid path: %v", err)
	}
	
	err = os.MkdirAll(invalidPath, 0755)
	if err != nil {
		t.Fatalf("Failed to create invalid path: %v", err)
	}

	// Create notie.toml in valid path
	validConfigPath := filepath.Join(validPath, "notie.toml")
	err = os.WriteFile(validConfigPath, []byte("# test config"), 0644)
	if err != nil {
		t.Fatalf("Failed to create valid config: %v", err)
	}

	// Create test notebooks
	err = queries.CreateNotebook("valid", validPath)
	if err != nil {
		t.Fatalf("Failed to create valid notebook: %v", err)
	}

	err = queries.CreateNotebook("invalid", invalidPath)
	if err != nil {
		t.Fatalf("Failed to create invalid notebook: %v", err)
	}

	err = queries.CreateNotebook("nonexistent", "/nonexistent/path")
	if err != nil {
		t.Fatalf("Failed to create nonexistent notebook: %v", err)
	}

	purged, failed, err := queries.PurgeNotebooks()
	if err != nil {
		t.Fatalf("PurgeNotebooks() failed: %v", err)
	}

	if len(purged) != 2 {
		t.Errorf("Expected 2 purged notebooks, got %d: %v", len(purged), purged)
	}

	if len(failed) != 0 {
		t.Errorf("Expected 0 failed notebooks, got %d: %v", len(failed), failed)
	}

	// Verify valid notebook still exists
	notebook, err := queries.GetNotebookByAlias("valid")
	if err != nil {
		t.Fatalf("Failed to get valid notebook: %v", err)
	}
	if notebook == nil {
		t.Error("Valid notebook should still exist")
	}

	// Verify invalid notebooks were purged
	notebook, err = queries.GetNotebookByAlias("invalid")
	if err != nil {
		t.Fatalf("Failed to check invalid notebook: %v", err)
	}
	if notebook != nil {
		t.Error("Invalid notebook should have been purged")
	}
}

func TestGetCurrentNotebook(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Test when no notebooks exist
	notebook, err := queries.GetCurrentNotebook()
	if err == nil {
		t.Error("Expected error when no current notebook exists")
	}
	if notebook != nil {
		t.Error("Expected nil notebook when none exists")
	}

	// Create a notebook (should be current)
	err = queries.CreateNotebook("test", "/test/path")
	if err != nil {
		t.Fatalf("Failed to create test notebook: %v", err)
	}

	// Test getting current notebook
	notebook, err = queries.GetCurrentNotebook()
	if err != nil {
		t.Fatalf("GetCurrentNotebook() failed: %v", err)
	}
	if notebook == nil {
		t.Fatal("Expected notebook, got nil")
	}
	if notebook.Alias != "test" {
		t.Errorf("Expected current notebook alias 'test', got '%s'", notebook.Alias)
	}
	if !notebook.IsCurrent {
		t.Error("Notebook should be marked as current")
	}
}

func TestSetCurrentNotebook(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Test setting current for non-existent notebook
	err := queries.SetCurrentNotebook("nonexistent")
	if err == nil {
		t.Error("Expected error when setting non-existent notebook as current")
	}

	// Create test notebooks
	err = queries.CreateNotebook("first", "/path/to/first")
	if err != nil {
		t.Fatalf("Failed to create first notebook: %v", err)
	}

	err = queries.CreateNotebook("second", "/path/to/second")
	if err != nil {
		t.Fatalf("Failed to create second notebook: %v", err)
	}

	// Verify first is current
	current, err := queries.GetCurrentNotebook()
	if err != nil {
		t.Fatalf("Failed to get current notebook: %v", err)
	}
	if current.Alias != "first" {
		t.Errorf("Expected first notebook to be current, got %s", current.Alias)
	}

	// Set second as current
	err = queries.SetCurrentNotebook("second")
	if err != nil {
		t.Fatalf("SetCurrentNotebook() failed: %v", err)
	}

	// Verify second is now current
	current, err = queries.GetCurrentNotebook()
	if err != nil {
		t.Fatalf("Failed to get current notebook after change: %v", err)
	}
	if current.Alias != "second" {
		t.Errorf("Expected second notebook to be current, got %s", current.Alias)
	}

	// Verify first is no longer current
	first, err := queries.GetNotebookByAlias("first")
	if err != nil {
		t.Fatalf("Failed to get first notebook: %v", err)
	}
	if first.IsCurrent {
		t.Error("First notebook should no longer be current")
	}
}

func TestNotebookExists(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Test non-existent notebook
	exists, err := queries.NotebookExists("nonexistent")
	if err != nil {
		t.Fatalf("NotebookExists() failed: %v", err)
	}
	if exists {
		t.Error("Non-existent notebook should not exist")
	}

	// Create a notebook
	err = queries.CreateNotebook("test", "/test/path")
	if err != nil {
		t.Fatalf("Failed to create test notebook: %v", err)
	}

	// Test existing notebook
	exists, err = queries.NotebookExists("test")
	if err != nil {
		t.Fatalf("NotebookExists() failed: %v", err)
	}
	if !exists {
		t.Error("Existing notebook should exist")
	}
}

// Integration test for typical workflow
func TestNotebookWorkflow(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	queries := NewNotebookQueries(db)

	// Create first notebook
	err := queries.CreateNotebook("work", "/path/to/work")
	if err != nil {
		t.Fatalf("Failed to create work notebook: %v", err)
	}

	// Verify it's current
	current, err := queries.GetCurrentNotebook()
	if err != nil {
		t.Fatalf("Failed to get current notebook: %v", err)
	}
	if current.Alias != "work" {
		t.Errorf("Expected work notebook to be current, got %s", current.Alias)
	}

	// Add more notebooks
	err = queries.CreateNotebook("personal", "/path/to/personal")
	if err != nil {
		t.Fatalf("Failed to create personal notebook: %v", err)
	}

	err = queries.CreateNotebook("temp", "/path/to/temp")
	if err != nil {
		t.Fatalf("Failed to create temp notebook: %v", err)
	}

	// List all notebooks
	notebooks, err := queries.ListNotebooks()
	if err != nil {
		t.Fatalf("Failed to list notebooks: %v", err)
	}
	if len(notebooks) != 3 {
		t.Errorf("Expected 3 notebooks, got %d", len(notebooks))
	}

	// Switch current notebook
	err = queries.SetCurrentNotebook("personal")
	if err != nil {
		t.Fatalf("Failed to set personal as current: %v", err)
	}

	// Verify switch worked
	current, err = queries.GetCurrentNotebook()
	if err != nil {
		t.Fatalf("Failed to get current after switch: %v", err)
	}
	if current.Alias != "personal" {
		t.Errorf("Expected personal notebook to be current, got %s", current.Alias)
	}

	// Delete temp notebook
	err = queries.DeleteNotebook("temp")
	if err != nil {
		t.Fatalf("Failed to delete temp notebook: %v", err)
	}

	// Verify deletion
	notebooks, err = queries.ListNotebooks()
	if err != nil {
		t.Fatalf("Failed to list notebooks after deletion: %v", err)
	}
	if len(notebooks) != 2 {
		t.Errorf("Expected 2 notebooks after deletion, got %d", len(notebooks))
	}

	// Verify temp doesn't exist
	exists, err := queries.NotebookExists("temp")
	if err != nil {
		t.Fatalf("Failed to check if temp exists: %v", err)
	}
	if exists {
		t.Error("Temp notebook should not exist after deletion")
	}
}
