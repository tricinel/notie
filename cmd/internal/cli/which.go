package cli

import (
	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var whichCmdExample = `  # Display which notebook is currently in use
  notie which`

var whichCmd = &cobra.Command{
	Use:     "which",
	GroupID: "notebooks",
	Short:   "Show which notebook is currently used",
	Aliases: []string{"current"},
	Example: whichCmdExample,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		notebook, err := db.Queries.GetCurrentNotebook()
		if err != nil {
			return log.Errorf("failed to get the current notebook: %w", err)
		}

		log.Info("You're currently using the '%s' notebook\n", notebook.Alias)
		return nil
	},
}
