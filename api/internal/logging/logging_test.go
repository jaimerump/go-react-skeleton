package logging

import (
	"log/slog"
	"testing"
)

func TestNew_ReturnsUsableLogger(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error", "ERROR", "", "bogus"}
	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			logger := New(level)
			if logger == nil {
				t.Fatal("New returned nil")
			}
			// A usable logger must not panic when invoked.
			logger.Info("test message", "level", level)
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in   string
		want slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"DEBUG", slog.LevelDebug},
		{" info ", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
		{"", slog.LevelInfo},
		{"nonsense", slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := parseLevel(tt.in); got != tt.want {
				t.Errorf("parseLevel(%q): got %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
