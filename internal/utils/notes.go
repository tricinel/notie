package utils

import (
	"strings"
	"time"

	"github.com/tricinel/notie/internal/config"
)

func GenerateNoteTitle(format string, args []string) string {
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		return strings.TrimSpace(args[0])
	}

	return time.Now().Format(format)
}

func RenderTemplate(title string, date time.Time, cfg *config.NotebookConfig) string {
	replacer := strings.NewReplacer(
		"{{title}}", title,
		"{{date}}", date.Format(cfg.DateFormat),
		"{{time}}", date.Format(cfg.TimeFormat),
	)

	return replacer.Replace(cfg.Template)
}
