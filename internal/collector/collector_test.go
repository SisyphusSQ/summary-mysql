package collector

import (
	"testing"
)

func TestParseUintSafe(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected uint64
	}{
		{"valid number", "123", 123},
		{"zero", "0", 0},
		{"empty string", "", 0},
		{"invalid number", "abc", 0},
		{"negative number", "-1", 0},
		{"float", "1.5", 0},
		{"large number", "18446744073709551615", 18446744073709551615},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseUintSafe(tt.input)
			if result != tt.expected {
				t.Errorf("parseUintSafe(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDBConfigDSN(t *testing.T) {
	cfg := &DBConfig{
		Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "password",
		Database: "testdb",
		Timeout:  30,
	}

	dsn := cfg.DSN()
	if dsn == "" {
		t.Error("DSN should not be empty")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig should not return nil")
	}
	if !cfg.CollectVariables {
		t.Error("CollectVariables should be true by default")
	}
	if !cfg.CollectStatus {
		t.Error("CollectStatus should be true by default")
	}
	if !cfg.Snapshot {
		t.Error("Snapshot should be true by default")
	}
}
