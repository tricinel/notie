package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/tricinel/notie/internal/log"
)

type NotebookConfig struct {
	InboxDir       string `toml:"inbox_dir"`
	FilenameFormat string `toml:"filename_format"`
	DateFormat     string `toml:"date_format"`
	TimeFormat     string `toml:"time_format"`
	Template       string `toml:"template"`
}

func DefaultNotebookConfig() *NotebookConfig {
	return &NotebookConfig{
		InboxDir:       "inbox",
		FilenameFormat: "2006-01-02-Monday",
		DateFormat:     "2006-01-02",
		TimeFormat:     "3:04 PM",
		Template: `# {{title}}
**Date:** {{date}}
**Time:** {{time}}`,
	}
}

func LoadNotebookConfig(notebookPath string) (*NotebookConfig, error) {
	config := DefaultNotebookConfig()

	userConfigPath := filepath.Join(notebookPath, "notie.toml")

	_, err := os.Stat(userConfigPath)
	if err == nil {
		userConfig := &NotebookConfig{}
		if _, err := toml.DecodeFile(userConfigPath, userConfig); err != nil {
			return nil, log.Errorf("failed to parse the user config: %w", err)
		}

		mergeConfigs(config, userConfig)
	}

	return config, nil
}

func CreateDefaultConfigFile(notebookPath string) error {
	configPath := filepath.Join(notebookPath, "notie.toml")

	_, err := os.Stat(configPath)
	if err == nil {
		return nil
	}

	defaultConfig := DefaultNotebookConfig()
	configContent := fmt.Sprintf(`# Notebook Configuration
# You can customize these settings for this notebook

# The default dir for new notes
inbox_dir = "%s"

# The format for the filename (Go time format)
filename_format = "%s"

# Date format for daily notes (Go time format)
date_format = "%s"

# The format string used to format the time (Go time format)
time_format = "%s"

# Template for new notes
# You can use placeholders that will be replaced at runtime
# {{title}} - The note title as you pass it when adding (defaults to today's date)
# {{date}} - The date when you created the note
# {{time}} - The time you created the note at
template = """
%s
"""
`, defaultConfig.InboxDir, defaultConfig.FilenameFormat, defaultConfig.DateFormat, defaultConfig.TimeFormat, defaultConfig.Template)

	return os.WriteFile(configPath, []byte(configContent), 0644)
}

func mergeConfigs(base, user *NotebookConfig) {
	if user.InboxDir != "" {
		base.InboxDir = user.InboxDir
	}

	if user.FilenameFormat != "" {
		base.FilenameFormat = user.FilenameFormat
	}

	if user.DateFormat != "" {
		base.DateFormat = user.DateFormat
	}

	if user.TimeFormat != "" {
		base.TimeFormat = user.TimeFormat
	}

	if user.Template != "" {
		base.Template = user.Template
	}
}
