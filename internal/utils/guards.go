package utils

import (
	"os"
	"path/filepath"

	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
)

func HasAnyNotebooks() error {
	var count = 0
	err := db.DB.QueryRow("SELECT COUNT(*) FROM notebooks").Scan(&count)
	if err != nil {
		return log.Errorf("failed to check notebooks: %w", err)
	}

	if count == 0 {
		return log.Errorf("no notebooks found. Create one with 'notie init' in a dedicated folder")
	}

	return nil
}

func NotebookExists(alias, targetPath string) error {
	exists, err := db.Queries.NotebookExists(alias)
	if err != nil {
		return log.Errorf("failed to check for existing notebook: %w", err)
	}

	if exists {
		return log.Errorf("notebook with alias '%s' already exists", alias)
	}

	configFilePath := filepath.Join(targetPath, "notie.toml")
	_, err = os.Stat(configFilePath)
	if err == nil {
		return log.Errorf("notebook config already exists at path: '%s'", targetPath)
	}

	return nil
}
