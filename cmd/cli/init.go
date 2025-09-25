package cli

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/tricinel/notie/internal/config"
	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var initCmdExample = `  # Initialise with current directory name as alias
  notie init

  # Initialise with custom alias
  notie init personal

  # Initialise with custom alias and switch to the notebook
  notie init personal --switch`

var initCmd = &cobra.Command{
	Use:     "init [alias]",
	Short:   "Initialise a new notebook in the current directory",
	GroupID: "notebooks",
	Example: initCmdExample,
	Aliases: []string{"create"},
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return log.Errorf("failed to get the current working directory: %w", err)
		}

		alias := filepath.Base(cwd)
		if len(args) > 0 {
			alias = args[0]
		}

		if err := utils.NotebookExists(alias, cwd); err != nil {
			return err
		}

		err = db.Queries.CreateNotebook(alias, cwd)
		if err != nil {
			return log.Errorf("failed to create notebook: %w", err)
		}

		err = config.CreateDefaultConfigFile(cwd)
		if err != nil {
			return log.Errorf("failed to create the default notie.toml file: %w", err)
		}

		log.Ok("✓ Initialised notebook '%s' at '%s'\n", alias, cwd)

		switchToNotebook, _ := cmd.Flags().GetBool("switch")
		if switchToNotebook {
			err = db.Queries.SetCurrentNotebook(alias)
			if err != nil {
				return log.Errorf("failed to switch to notebook: %w", err)
			}
			log.Info("Switched to notebook: '%s'\n", alias)
		}

		err = ensureCurrentNotebookWithDefault(alias)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	initCmd.Flags().BoolP("switch", "s", false, "Switch to the notebook after initialising it")
}

func ensureCurrentNotebookWithDefault(alias string) error {
	_, err := db.Queries.GetCurrentNotebook()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.Queries.SetCurrentNotebook(alias)
		}
		return err
	}

	return nil
}
