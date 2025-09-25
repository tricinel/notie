package db

import (
	"database/sql"
	"os"
	"path/filepath"

	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/models"
)

type NotebookQueries struct {
	db *sql.DB
}

func NewNotebookQueries(db *sql.DB) *NotebookQueries {
	return &NotebookQueries{db: db}
}

func (q *NotebookQueries) CreateNotebook(alias, path string) error {
	// If this is the first notebook, set it as current 
	var isCurrent = false
	var count = 0
	err := q.db.QueryRow(`SELECT COUNT(*) FROM notebooks`).Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		isCurrent = true
	}

	_, err = q.db.Exec(`
		INSERT INTO notebooks (alias, path, is_current) 
		VALUES (?, ?, ?)
	`, alias, path, isCurrent)
	return err
}

func (q *NotebookQueries) GetNotebookByAlias(alias string) (*models.Notebook, error) {
	var notebook models.Notebook
	err := q.db.QueryRow(`
		SELECT id, alias, path, is_current 
		FROM notebooks 
		WHERE alias = ?
	`, alias).Scan(
		&notebook.ID, &notebook.Alias, &notebook.Path,
		&notebook.IsCurrent,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &notebook, nil
}

func (q *NotebookQueries) ListNotebooks() ([]models.Notebook, error) {
	rows, err := q.db.Query(`
		SELECT id, alias, path, is_current, created_at
		FROM notebooks 
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err := rows.Close(); err != nil {
			_ = log.Errorf("Error closing rows: %v\n", err)
		}
	}()

	var notebooks []models.Notebook
	for rows.Next() {
		var notebook models.Notebook
		err := rows.Scan(
			&notebook.ID, &notebook.Alias, &notebook.Path,
			&notebook.IsCurrent, &notebook.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		notebooks = append(notebooks, notebook)
	}
	return notebooks, nil
}

func (q *NotebookQueries) DeleteNotebook(alias string) error {
	result, err := q.db.Exec(`DELETE FROM notebooks WHERE alias = ?`, alias)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return log.Errorf("notebook with alias '%s' not found", alias)
	}

	return nil
}

func (q *NotebookQueries) PurgeNotebooks() ([]string, []string, error) {
	notebooks, err := q.ListNotebooks()
	if err != nil {
		return nil, nil, err
	}

	var purgedAliases []string
	var failedAliases []string

	for _, notebook := range notebooks {
		notebookConfiFilePath := filepath.Join(notebook.Path, "notie.toml")
		if _, err := os.Stat(notebookConfiFilePath); os.IsNotExist(err) {
			if err := q.DeleteNotebook(notebook.Alias); err != nil {
				failedAliases = append(failedAliases, notebook.Alias)
				continue
			}
			purgedAliases = append(purgedAliases, notebook.Alias)
		} else if err != nil {
			failedAliases = append(failedAliases, notebook.Alias)
		}
	}

	return purgedAliases, failedAliases, nil
}

func (q *NotebookQueries) GetCurrentNotebook() (*models.Notebook, error) {
	var notebook models.Notebook
	err := q.db.QueryRow(`
		SELECT id, alias, path, is_current
		FROM notebooks 
		WHERE is_current = TRUE
	`).Scan(
		&notebook.ID, &notebook.Alias, &notebook.Path,
		&notebook.IsCurrent,
	)

	if err == sql.ErrNoRows {
		return nil, log.Errorf("no current notebook found")
	}
	if err != nil {
		return nil, err
	}
	return &notebook, nil
}

func (q *NotebookQueries) SetCurrentNotebook(alias string) error {
	// First, check if the alias exists
	exists, err := q.NotebookExists(alias)
	if err != nil {
		return err
	}

	if !exists {
		return log.Errorf("no notebook with alias '%s' found", alias)
	}

	// Then, unset any existing current
	_, err = q.db.Exec(`UPDATE notebooks SET is_current = FALSE`)
	if err != nil {
		return err
	}

	// Then set the new current
	_, err = q.db.Exec(`
		UPDATE notebooks 
		SET is_current = TRUE 
		WHERE alias = ?
	`, alias)
	return err
}

func (q *NotebookQueries) NotebookExists(alias string) (bool, error) {
	var count int
	err := q.db.QueryRow(`SELECT COUNT(*) FROM notebooks WHERE alias = ?`, alias).Scan(&count)
	return count > 0, err
}

var Queries *NotebookQueries

// InitQueries initializes the global queries instance
func InitQueries() {
	Queries = NewNotebookQueries(DB)
}
