package utils

import (
	"strings"
	"testing"
	"time"

	"github.com/tricinel/notie/internal/config"
)

func TestGenerateNoteTitle(t *testing.T) {
	tests := []struct {
		name     string
		format   string
		args     []string
		expected func(string) bool
		desc     string
	}{
		{
			name:   "with custom title",
			format: "2006-01-02",
			args:   []string{"My Custom Title"},
			expected: func(result string) bool {
				return result == "My Custom Title"
			},
			desc: "should return custom title when provided",
		},
		{
			name:   "with custom title with whitespace",
			format: "2006-01-02",
			args:   []string{"  My Custom Title  "},
			expected: func(result string) bool {
				return result == "My Custom Title"
			},
			desc: "should trim whitespace from custom title",
		},
		{
			name:   "with empty string arg",
			format: "2006-01-02",
			args:   []string{""},
			expected: func(result string) bool {
				// Should be today's date in format
				return len(result) == 10 && strings.Contains(result, "-")
			},
			desc: "should use date format when empty string provided",
		},
		{
			name:   "with whitespace only arg",
			format: "2006-01-02",
			args:   []string{"   "},
			expected: func(result string) bool {
				return len(result) == 10 && strings.Contains(result, "-")
			},
			desc: "should use date format when only whitespace provided",
		},
		{
			name:   "with no args",
			format: "2006-01-02",
			args:   []string{},
			expected: func(result string) bool {
				return len(result) == 10 && strings.Contains(result, "-")
			},
			desc: "should use date format when no args provided",
		},
		{
			name:   "with custom time format",
			format: "15:04:05",
			args:   []string{},
			expected: func(result string) bool {
				return len(result) == 8 && strings.Count(result, ":") == 2
			},
			desc: "should handle custom time format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateNoteTitle(tt.format, tt.args)
			if !tt.expected(result) {
				t.Errorf("GenerateNoteTitle() = %v, %s", result, tt.desc)
			}
		})
	}
}

func TestRenderTemplate(t *testing.T) {
	testTime := time.Date(2024, 3, 15, 14, 30, 45, 0, time.UTC)

	tests := []struct {
		name     string
		title    string
		date     time.Time
		cfg      *config.NotebookConfig
		expected string
	}{
		{
			name:  "basic template replacement",
			title: "My Note",
			date:  testTime,
			cfg: &config.NotebookConfig{
				DateFormat: "2006-01-02",
				TimeFormat: "15:04",
				Template:   "# {{title}}\nDate: {{date}}\nTime: {{time}}",
			},
			expected: "# My Note\nDate: 2024-03-15\nTime: 14:30",
		},
		{
			name:  "template with multiple title occurrences",
			title: "Test",
			date:  testTime,
			cfg: &config.NotebookConfig{
				DateFormat: "Jan 2, 2006",
				TimeFormat: "3:04 PM",
				Template:   "{{title}} - {{title}} on {{date}}",
			},
			expected: "Test - Test on Mar 15, 2024",
		},
		{
			name:  "template with no replacements",
			title: "Any Title",
			date:  testTime,
			cfg: &config.NotebookConfig{
				DateFormat: "2006-01-02",
				TimeFormat: "15:04",
				Template:   "Static content with no variables",
			},
			expected: "Static content with no variables",
		},
		{
			name:  "empty template",
			title: "Title",
			date:  testTime,
			cfg: &config.NotebookConfig{
				DateFormat: "2006-01-02",
				TimeFormat: "15:04",
				Template:   "",
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RenderTemplate(tt.title, tt.date, tt.cfg)
			if result != tt.expected {
				t.Errorf("RenderTemplate() = %q, expected %q", result, tt.expected)
			}
		})
	}
}

func TestRenderTemplateWithSpecialCharacters(t *testing.T) {
	testTime := time.Date(2024, 12, 25, 9, 15, 30, 0, time.UTC)

	cfg := &config.NotebookConfig{
		DateFormat: "2006-01-02",
		TimeFormat: "15:04:05",
		Template:   "{{title}} created on {{date}} at {{time}}",
	}

	tests := []struct {
		title    string
		expected string
	}{
		{
			"Normal Title",
			"Normal Title created on 2024-12-25 at 09:15:30",
		},
		{
			"Title with {{braces}}",
			"Title with {{braces}} created on 2024-12-25 at 09:15:30",
		},
		{
			"",
			" created on 2024-12-25 at 09:15:30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			result := RenderTemplate(tt.title, testTime, cfg)
			if result != tt.expected {
				t.Errorf("RenderTemplate() = %q, expected %q", result, tt.expected)
			}
		})
	}
}

func TestRenderTemplateWithDefaultConfig(t *testing.T) {
	testTime := time.Date(2024, 3, 15, 14, 30, 45, 0, time.UTC)

	cfg := &config.NotebookConfig{
		FilenameFormat: "2006-01-02-Monday",
		DateFormat:     "2006-01-02",
		TimeFormat:     "3:04 PM",
		Template: `# {{title}}
**Date:** {{date}}
**Time:** {{time}}`,
	}

	result := RenderTemplate("My Daily Note", testTime, cfg)

	expected := `# My Daily Note
**Date:** 2024-03-15
**Time:** 2:30 PM`

	if result != expected {
		t.Errorf("RenderTemplate() with default config = %q, expected %q", result, expected)
	}
}

func TestRenderTemplateEdgeCases(t *testing.T) {
	testTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("template with only placeholders", func(t *testing.T) {
		cfg := &config.NotebookConfig{
			DateFormat: "2006-01-02",
			TimeFormat: "15:04",
			Template:   "{{title}}{{date}}{{time}}",
		}

		result := RenderTemplate("Test", testTime, cfg)
		expected := "Test2024-01-0100:00"

		if result != expected {
			t.Errorf("RenderTemplate() = %q, expected %q", result, expected)
		}
	})
}
