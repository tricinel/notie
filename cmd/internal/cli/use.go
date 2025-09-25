package cli

import (
	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var useCmdExample = `  # Set the notebook with the alias as current and switch to it
  notie use personal`

var useCmd = &cobra.Command{
	Use:     "use <alias>",
	GroupID: "notebooks",
	Short:   "Use the notebook with the alias",
	Example: useCmdExample,
	Aliases: []string{"switch"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		err := db.Queries.SetCurrentNotebook(args[0])
		if err != nil {
			return log.Errorf("failed to set the current notebook: %w", err)
		}

		log.Ok("✓ Switched to notebook '%s'\n", args[0])
		return nil
	},
}
