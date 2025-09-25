package cli

import (
	"github.com/spf13/cobra"
	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var removeCmdExample = `  # Remove the notebook with the alias
  notie remove personal`

var removeCmd = &cobra.Command{
	Use:     "remove <alias>",
	Short:   "Remove an existing notebook",
	GroupID: "notebooks",
	Example: removeCmdExample,
	Aliases: []string{"delete", "rm"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		err := db.Queries.DeleteNotebook(args[0])
		if err != nil {
			return log.Errorf("failed to remove notebook: %w", err)
		}

		log.Ok("✓ Notebook '%s' removed'\n", args[0])
		return nil
	},
}
