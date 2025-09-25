package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/config"
	"github.com/tricinel/notie/internal/db"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/utils"
)

var dailyCmdExample = `  # Add or open today's daily note
  notie daily

  # Add or open tomorrow's daily note
  notie daily +1
	
  # Add or open yesterday's daily note
  notie daily -1

  # Add or open the daily note from 7 days ago
  notie daily -7`

var dailyCmd = &cobra.Command{
	Use:     "daily [today|yesterday|tomorrow]",
	Aliases: []string{"journal"},
	Short:   "Add a new daily note",
	GroupID: "notes",
	Args:    cobra.MaximumNArgs(1),
	Example: dailyCmdExample,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.HasAnyNotebooks(); err != nil {
			return err
		}

		notebook, err := db.Queries.GetCurrentNotebook()
		if err != nil {
			return log.Errorf("failed to get the current notebook: %w", err)
		}

		var targetDate time.Time

		if len(args) == 0 {
			targetDate = time.Now()
		} else {
			arg := args[0]

			if strings.HasPrefix(arg, "+") || strings.HasPrefix(arg, "-") {
				days, err := strconv.Atoi(arg)
				if err != nil {
					return log.Errorf("invalid day offset: %s", arg)
				}
				targetDate = time.Now().AddDate(0, 0, days)
			}
		}

		cfg, err := config.LoadNotebookConfig(notebook.Path)
		if err != nil {
			return err
		}

		title := targetDate.Format(cfg.FilenameFormat)
		filename := utils.EnsureMarkdownExtension(title)
		filePath := notebook.Path
		filePath = filepath.Join(filePath, filename)

		forceCreate, _ := cmd.Flags().GetBool("force")

		_, err = os.Stat(filePath)
		if err != nil {
			if !forceCreate {
				return log.Errorf("the note doesn't exist: %s\nuse --force to create", filename)
			}

			if err := utils.CreateFileWithContent(filePath, title, targetDate, cfg); err != nil {
				return log.Errorf("failed to create note: %w", err)
			}
		}

		return utils.OpenInEditor(filePath)
	},
}

func init() {
	dailyCmd.Flags().BoolP("force", "f", false, "Create the file if it doesn't exist.")
}
