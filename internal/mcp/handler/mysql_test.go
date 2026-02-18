package handler

import (
	"testing"
)

func TestSanitizeError(t *testing.T) {
	tests := []struct {
		name     string
		input    error
		expected string
	}{
		{"nil error", nil, "unknown error"},
		{"connection refused", &mockError{"connection refused"}, "MySQL connection refused"},
		{"timeout", &mockError{"timeout"}, "MySQL connection timeout"},
		{"access denied", &mockError{"access denied"}, "MySQL authentication failed"},
		{"unknown database", &mockError{"unknown database"}, "MySQL database not found"},
		{"generic error", &mockError{"some error"}, "MySQL error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeError(tt.input)
			if result != tt.expected {
				t.Errorf("sanitizeError() = %q, want %q", result, tt.expected)
			}
		})
	}
}

type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}

func TestGetStringArg(t *testing.T) {
	args := map[string]interface{}{
		"host":  "localhost",
		"port":  float64(3306),
		"empty": "",
	}

	tests := []struct {
		name       string
		key        string
		defaultVal string
		expected   string
	}{
		{"existing key", "host", "default", "localhost"},
		{"missing key with default", "missing", "default", "default"},
		{"empty string value", "empty", "default", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getStringArg(args, tt.key, tt.defaultVal)
			if result != tt.expected {
				t.Errorf("getStringArg(%q, %q) = %q, want %q", tt.key, tt.defaultVal, result, tt.expected)
			}
		})
	}
}

func TestGetFloat64Arg(t *testing.T) {
	args := map[string]interface{}{
		"port": float64(3306),
	}

	tests := []struct {
		name       string
		key        string
		defaultVal float64
		expected   float64
	}{
		{"existing key", "port", 0, 3306},
		{"missing key with default", "missing", 3306, 3306},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getFloat64Arg(args, tt.key, tt.defaultVal)
			if result != tt.expected {
				t.Errorf("getFloat64Arg(%q, %v) = %v, want %v", tt.key, tt.defaultVal, result, tt.expected)
			}
		})
	}
}

func TestGetBoolArg(t *testing.T) {
	args := map[string]interface{}{
		"enabled": true,
	}

	tests := []struct {
		name       string
		key        string
		defaultVal bool
		expected   bool
	}{
		{"existing key", "enabled", false, true},
		{"missing key with default", "missing", true, true},
		{"missing key with false default", "missing", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getBoolArg(args, tt.key, tt.defaultVal)
			if result != tt.expected {
				t.Errorf("getBoolArg(%q, %v) = %v, want %v", tt.key, tt.defaultVal, result, tt.expected)
			}
		})
	}
}

func TestMatchesPattern(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		pattern  string
		expected bool
	}{
		{"empty pattern", "test", "", true},
		{"exact match", "test", "test", true},
		{"prefix wildcard", "test", "tes%", true},
		{"no match", "test", "abc%", false},
		{"prefix match", "testing", "test%", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesPattern(tt.s, tt.pattern)
			if result != tt.expected {
				t.Errorf("matchesPattern(%q, %q) = %v, want %v", tt.s, tt.pattern, result, tt.expected)
			}
		})
	}
}
