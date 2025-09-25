package db

func runMigrations() error {
	notebooksTable := `
	CREATE TABLE IF NOT EXISTS notebooks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		alias TEXT UNIQUE NOT NULL,
		path TEXT NOT NULL,
		is_current BOOLEAN DEFAULT FALSE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := DB.Exec(notebooksTable)
	return err
}
