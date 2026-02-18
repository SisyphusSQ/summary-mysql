package formatter

import (
	"testing"
	"time"

	"github.com/SisyphusSQ/summary-mysql/internal/collector"
)

func TestNewFormatter(t *testing.T) {
	tests := []struct {
		name      string
		format    string
		expectErr bool
	}{
		{"json format", "json", false},
		{"text format", "text", false},
		{"invalid format", "xml", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := NewFormatter(tt.format)
			if tt.expectErr && err == nil {
				t.Errorf("Expected error for format %q, got nil", tt.format)
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error for format %q: %v", tt.format, err)
			}
			if f != nil && f.Name() != tt.format {
				t.Errorf("Formatter name = %q, want %q", f.Name(), tt.format)
			}
		})
	}
}

func TestJSONFormatter(t *testing.T) {
	f := NewJSONFormatter()
	info := &collector.MySQLInfo{
		Timestamp: time.Now(),
		Version:   "8.0.0",
	}

	output, err := f.Format(info)
	if err != nil {
		t.Errorf("Format error: %v", err)
	}
	if output == "" {
		t.Error("Output should not be empty")
	}
	if len(output) < 10 {
		t.Errorf("Output too short: %s", output)
	}
}

func TestTextFormatter(t *testing.T) {
	f := NewTextFormatter()
	info := &collector.MySQLInfo{
		Timestamp: time.Now(),
		Version:   "8.0.0",
		Databases: []string{"mysql", "test"},
	}

	output, err := f.Format(info)
	if err != nil {
		t.Errorf("Format error: %v", err)
	}
	if output == "" {
		t.Error("Output should not be empty")
	}
	if len(output) < 20 {
		t.Errorf("Output too short: %s", output)
	}
}
