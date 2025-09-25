package cli

import (
	"github.com/spf13/cobra"
	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var notebooksCmdExample = `  # List all the existing notebooks
  notie list`

var notebooksCmd = &cobra.Command{
	Use:     "notebooks",
	Short:   "List all existing notebooks",
	GroupID: "notebooks",
	Example: notebooksCmdExample,
	RunE: func(cmd *cobra.Command, args []string) error {
		notebooks, err := db.Queries.ListNotebooks()
		if err != nil {
			return log.Errorf("failed to list notebooks: %w", err)
		}

		utils.FormatNotebookList(notebooks)

		return nil
	},
}
