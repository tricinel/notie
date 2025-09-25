// Package config provides the config used in notie
package config

import (
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	ConfigDir    string
	DatabasePath string
}

var AppConfig *Config

func InitConfig() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	appDir := filepath.Join(configDir, "notie")

	if err := os.MkdirAll(appDir, 0755); err != nil {
		return err
	}

	AppConfig = &Config{
		ConfigDir:    configDir,
		DatabasePath: filepath.Join(configDir, "notie.db"),
	}

	return nil
}
