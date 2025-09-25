// Package cli has all the cli commands used in notie
package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/tricinel/notie/internal/log"
)

var (
	verbose bool
	debug   bool
	noColor bool
)

var rootCmd = &cobra.Command{
	Use:           "notie",
	Short:         "A CLI tool for managing notebooks and notes",
	Long:          "notie is a command-line tool for organising and managing your notes in different notebooks.",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		logger := log.New(log.Config{
			Verbose: verbose,
			Debug:   debug,
			NoColor: noColor,
		})
		log.SetGlobal(logger)
	},
}

func Parse() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Add the flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable coloured output")

	// Add the groups
	rootCmd.AddGroup(&cobra.Group{ID: "notebooks", Title: "Notebook management:"})
	rootCmd.AddGroup(&cobra.Group{ID: "notes", Title: "Note management:"})

	// All the notebooks subcommands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(notebooksCmd)
	rootCmd.AddCommand(useCmd)
	rootCmd.AddCommand(whichCmd)
	rootCmd.AddCommand(openCmd)
	rootCmd.AddCommand(purgeCmd)

	// All the notes subcommands
	rootCmd.AddCommand(writeCmd)
	rootCmd.AddCommand(dailyCmd)
	rootCmd.AddCommand(notesCmd)
}
