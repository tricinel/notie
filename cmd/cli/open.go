package cli

import (
	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var openCmdExample = `  # Open the current notebook
  notie open`

var openCmd = &cobra.Command{
	Use:     "open",
	Short:   "Open the current notebook in your editor",
	GroupID: "notebooks",
	Example: openCmdExample,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		notebook, err := db.Queries.GetCurrentNotebook()
		if err != nil {
			return log.Errorf("failed to get the current notebook: %w", err)
		}

		return utils.OpenInEditor(notebook.Path)
	},
}
