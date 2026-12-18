// Package logging constructs the application's structured logger. Per ADR 0001
// logging is done with the standard library log/slog, and a logger is injected
// into services and handlers rather than read from a global.
package logging

import (
	"log/slog"
	"os"
	"strings"
)

// New returns a slog.Logger that writes JSON to stdout at the given minimum
// level. The level string is case-insensitive (debug, info, warn, error);
// anything unrecognised (including empty) falls back to info.
func New(level string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLevel(level),
	})
	return slog.New(handler)
}

// parseLevel maps a level string to an slog.Level, defaulting to info.
func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
