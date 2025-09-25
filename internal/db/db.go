// Package db deals with the database
package db

import (
	"database/sql"

	"github.com/tricinel/notie/internal/config"
	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() error {
	var err error

	DB, err = sql.Open("sqlite", config.AppConfig.DatabasePath)
	if err != nil {
		return err
	}

	return runMigrations()
}

func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}

	return nil
}
