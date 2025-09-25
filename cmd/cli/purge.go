package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var purgeCmdExample = `  # Purge all notebooks that are no longer on the filesystem, but exist in the database
  notie purge`

var purgeCmd = &cobra.Command{
	Use:     "purge",
	Short:   "Purge deleted notebooks on the filesystem from the database",
	GroupID: "notebooks",
	Example: purgeCmdExample,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		purgedAliases, failedAliases, err := db.Queries.PurgeNotebooks()
		if err != nil {
			return log.Errorf("failed to purge notebooks: %w", err)
		}

		if len(purgedAliases) == 0 && len(failedAliases) == 0 {
			log.Info("No notebooks needed to be purged")
		} else {
			if len(purgedAliases) > 0 {
				log.Ok("✓ Purged %d notebook(s): %s\n", len(purgedAliases), strings.Join(purgedAliases, ", "))
			}
			if len(failedAliases) > 0 {
				log.Warn("Failed to purge %d notebook(s): %s\n", len(failedAliases), strings.Join(failedAliases, ", "))
			}
		}

		return nil
	},
}
