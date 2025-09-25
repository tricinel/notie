package utils

import (
	"testing"
)

func TestSanitiseFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal filename",
			input:    "document.txt",
			expected: "document.txt",
		},
		{
			name:     "filename with spaces",
			input:    "my document.txt",
			expected: "my_document.txt",
		},
		{
			name:     "filename with special chars",
			input:    "file@#$%.txt",
			expected: "file____.txt",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "note",
		},
		{
			name:     "only invalid chars",
			input:    "@#$%",
			expected: "note",
		},
		{
			name:     "filename with underscores and dashes",
			input:    "my-file_name.txt",
			expected: "my-file_name.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitiseFilename(tt.input)
			if result != tt.expected {
				t.Errorf("SanitiseFilename(%q) = %q; wanted %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestEnsureMarkdownExtension(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "filename without any extension",
			input:    "filename",
			expected: "filename.md",
		},
		{
			name:     "filename with markdown extension",
			input:    "filename.md",
			expected: "filename.md",
		},
		{
			name:     "filename with different extension",
			input:    "filename.txt",
			expected: "filename.txt.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EnsureMarkdownExtension(tt.input)
			if result != tt.expected {
				t.Errorf("EnsureMarkdownExtension(%q) = %q; wanted %q", tt.input, result, tt.expected)
			}
		})
	}
}
