package utils

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tricinel/notie/internal/config"
	"github.com/tricinel/notie/internal/log"
)

func EnsureFileExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		file, err := os.Create(filePath)
		if err != nil {
			return err
		}
		log.Info("Created file at '%s'", filePath)

		defer func() {
			if err := file.Close(); err != nil {
				_ = log.Errorf("Error closing the file: %v\n", err)
			}
		}()
	}

	return nil
}

func MarkdownFiles(dirPath string) ([]string, error) {
	var markdownFiles []string

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".md") {
			nameWithoutExt := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
			markdownFiles = append(markdownFiles, nameWithoutExt)
		}

		return nil
	})

	return markdownFiles, err
}

func SanitiseFilename(name string) string {
	var invalidChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)
	clean := invalidChars.ReplaceAllString(name, "_")
	clean = strings.Trim(clean, " .")
	if clean == "" || strings.Trim(clean, "_") == "" {
		clean = "note"
	}
	return clean
}

func EnsureMarkdownExtension(filename string) string {
	if strings.ToLower(filepath.Ext(filename)) != ".md" {
		filename += ".md"
	}
	return filename
}

func CreateFileWithContent(filePath, title string, date time.Time, cfg *config.NotebookConfig) error {
	if err := EnsureFileExists(filePath); err != nil {
		return err
	}

	content := RenderTemplate(title, date, cfg)

	return os.WriteFile(filePath, []byte(content), 0644)
}
