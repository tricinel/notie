package cli

import (
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/config"
	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var writeCmdExample = `  # Add a note, the title defaults to today's date
  notie add

  # Add a note, giving it a title
  notie add Meeting_notes

  # Add a note with a title and place it in a folder.
  # The folder will be created if it doesn't exist.
  notie add Meeting_notes --dir=meetings`

var writeCmd = &cobra.Command{
	Use:     "write <title>",
	Short:   "Add a new note in the current notebook",
	GroupID: "notes",
	Example: writeCmdExample,
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		notebook, err := db.Queries.GetCurrentNotebook()
		if err != nil {
			return log.Errorf("failed to get the current notebook: %w", err)
		}

		cfg, err := config.LoadNotebookConfig(notebook.Path)
		if err != nil {
			return err
		}
		title := utils.GenerateNoteTitle(cfg.FilenameFormat, args)
		filename := utils.SanitiseFilename(title)
		filename = utils.EnsureMarkdownExtension(filename)

		filePath := notebook.Path

		dir, _ := cmd.Flags().GetString("dir")
		if dir != "" {
			filePath = filepath.Join(filePath, dir)
		} else {
			filePath = filepath.Join(filePath, cfg.InboxDir)
		}

		filePath = filepath.Join(filePath, filename)

		if err := utils.CreateFileWithContent(filePath, title, time.Now(), cfg); err != nil {
			return log.Errorf("failed to create note: %w", err)
		}

		return utils.OpenInEditor(filePath)
	},
}

func init() {
	writeCmd.Flags().StringP("dir", "d", "", "Place note in specified directory.")
}
