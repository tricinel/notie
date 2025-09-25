package utils

import (
	"github.com/fatih/color"
	"github.com/tricinel/notie/internal/log"
	"github.com/tricinel/notie/internal/models"
)

func FormatNotebookList(notebooks []models.Notebook) {
	if len(notebooks) == 0 {
		log.Info("No notebooks found.")
		return
	}

	green := color.New(color.FgGreen)
	nocolor := color.New(color.Reset)

	for _, notebook := range notebooks {
		line := nocolor.Sprintf("%s -> %s", notebook.Alias, notebook.Path)

		if notebook.IsCurrent {
			line += green.Sprintf(" [current]")
		}

		log.Plain(line)
	}
}
