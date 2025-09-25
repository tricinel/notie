// Package log provides various ways to log to the console
package log

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/fatih/color"
)

var (
	globalLogger *Logger
	once         sync.Once
)

type Config struct {
	NoColor bool
	Verbose bool
	Debug   bool
}

type Logger struct {
	config       Config
	stdout       io.Writer
	stderr       io.Writer
	errorColor   *color.Color
	warningColor *color.Color
	successColor *color.Color
	infoColor    *color.Color
	debugColor   *color.Color
}

func New(cfg Config) *Logger {
	logger := &Logger{
		config: cfg,
		stdout: os.Stdout,
		stderr: os.Stderr,
	}

	logger.errorColor = color.New(color.FgRed, color.Bold)
	logger.warningColor = color.New(color.FgYellow)
	logger.successColor = color.New(color.FgGreen)
	logger.infoColor = color.New(color.FgBlue)
	logger.debugColor = color.New(color.Reset)

	if cfg.NoColor {
		color.NoColor = true
	}

	return logger
}

func NewWithDefault() *Logger {
	return New(Config{
		Debug: os.Getenv("DEBUG") != "",
	})
}

func SetGlobal(logger *Logger) {
	globalLogger = logger
}

func Global() *Logger {
	if globalLogger == nil {
		once.Do(func() {
			globalLogger = NewWithDefault()
		})
	}

	return globalLogger
}

// Global convenience functions

func Error(format string, args ...any) error {
	return Global().Error(format, args...)
}

func Errorf(format string, args ...any) error {
	return Global().Errorf(format, args...)
}

func Fatal(format string, args ...any) {
	Global().Fatal(format, args...)
}

func Warn(format string, args ...any) {
	Global().Warn(format, args...)
}

func Ok(format string, args ...any) {
	Global().Ok(format, args...)
}

func Info(format string, args ...any) {
	Global().Info(format, args...)
}

func Verbose(format string, args ...any) {
	Global().Verbose(format, args...)
}

func Plain(format string, args ...any) {
	Global().Plain(format, args...)
}

func Debug(format string, args ...any) {
	Global().Debug(format, args...)
}

// We keep instance methods for flexibility (testing, custom loggers, etc.)

func (logger *Logger) Error(format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	_, _ = logger.errorColor.Fprintf(logger.stderr, "Error: %s\n", msg)
	return fmt.Errorf("%s", msg)
}

func (logger *Logger) Errorf(format string, args ...any) error {
	err := fmt.Errorf(format, args...)

	msg := err.Error()
	_, _ = logger.errorColor.Fprintf(logger.stderr, "Error: %s\n", msg)
	return err
}

func (logger *Logger) Fatal(format string, args ...any) {
	_ = logger.Errorf(format, args...)
	os.Exit(1)
}

func (logger *Logger) Warn(format string, args ...any) {
	_, _ = logger.warningColor.Fprintf(logger.stdout, "Warning: %s\n", fmt.Sprintf(format, args...))
}

func (logger *Logger) Ok(format string, args ...any) {
	_, _ = logger.successColor.Fprintf(logger.stdout, "%s\n", fmt.Sprintf(format, args...))
}

func (logger *Logger) Info(format string, args ...any) {
	_, _ = logger.infoColor.Fprintf(logger.stdout, "%s\n", fmt.Sprintf(format, args...))
}

func (logger *Logger) Verbose(format string, args ...any) {
	if !logger.config.Verbose {
		return
	}

	_, _ = fmt.Fprintf(logger.stdout, "%s\n", fmt.Sprintf(format, args...))
}

func (logger *Logger) Plain(format string, args ...any) {
	_, _ = fmt.Fprintf(logger.stdout, format+"\n", args...)
}

func (logger *Logger) Debug(format string, args ...any) {
	if !logger.config.Debug {
		return
	}

	_, _ = logger.debugColor.Fprintf(logger.stderr, "Debug: %s\n", fmt.Sprintf(format, args...))
}
