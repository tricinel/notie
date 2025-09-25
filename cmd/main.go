package main

import (
	"fmt"
	"os"

	"github.com/tricinel/notie/cmd/internal/cli"
	"github.com/tricinel/notie/internal/config"
	"github.com/tricinel/notie/internal/db"
)

func main() {
	// We ignore the cli output flags at this stage
	if err := config.InitConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialise config: %v\n", err)
		os.Exit(1)
	}

	if err := db.InitDB(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialise the database: %v\n", err)
		os.Exit(1)
	}

	defer func() {
		if err := db.CloseDB(); err != nil {
			fmt.Fprintf(os.Stderr, "Error closing database: %v\n", err)
		}
	}()

	db.InitQueries()

	cli.Parse()
}
