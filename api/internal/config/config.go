// Package config loads application configuration from the environment into a
// typed struct. Per ADR 0001 it is loaded once at startup and passed to
// services at construction (12-factor); services never read the environment
// themselves.
package config

import "os"

// Config holds the application configuration read from the environment.
//
// It intentionally carries only the cross-cutting settings the skeleton needs
// today. Feature- and infrastructure-specific values (DB URL, ports, queue
// settings) are added alongside the code that consumes them.
type Config struct {
	// AppName identifies the running application, e.g. in log output.
	AppName string
	// LogLevel is the minimum log level to emit (debug, info, warn, error).
	LogLevel string
}

// Load reads configuration from the environment, applying defaults for any
// variable that is unset.
func Load() Config {
	return Config{
		AppName:  getEnv("APP_NAME", "app"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
}

// getEnv returns the value of the environment variable key, or fallback if it
// is unset or empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
