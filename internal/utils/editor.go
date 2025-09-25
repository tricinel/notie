package utils

import (
	"os"
	"os/exec"
	"runtime"

	"github.com/tricinel/notie/internal/log"
)

func OpenInEditor(filePath string) error {
	editor := getEditor()

	if err := EnsureFileExists(filePath); err != nil {
		return log.Errorf("failed to create the file: %w", err)
	}

	cmd := exec.Command(editor, filePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func getEditor() string {
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}

	if editor := os.Getenv("VISUAL"); editor != "" {
		return editor
	}

	// Platform-specific defaults
	switch runtime.GOOS {
	case "windows":
		return "notepad"
	case "darwin":
		return "vim"
	default:
		return "vim"
	}
}
