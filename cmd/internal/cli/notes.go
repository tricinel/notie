package cli

import (
	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var notesCmdExample = `  # Open the current notebook
  notie open`

var notesCmd = &cobra.Command{
	Use:     "notes",
	Short:   "List the notes from the current notebook in your editor",
	GroupID: "notes",
	Example: notesCmdExample,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		notebook, err := db.Queries.GetCurrentNotebook()
		if err != nil {
			return log.Errorf("failed to get the current notebook: %w", err)
		}

		notes, err := utils.MarkdownFiles(notebook.Path)
		if err != nil {
			return log.Errorf("failed to get the notes in the notebook path: %w", err)
		}

		for _, note := range notes {
			log.Plain(note)
		}

		return nil
	},
}
