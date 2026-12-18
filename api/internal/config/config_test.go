package config

import "testing"

func TestLoad_Defaults(t *testing.T) {
	// t.Setenv ensures the vars are cleared (and restored) for this test.
	t.Setenv("APP_NAME", "")
	t.Setenv("LOG_LEVEL", "")

	cfg := Load()

	if cfg.AppName != "app" {
		t.Errorf("AppName: got %q, want %q", cfg.AppName, "app")
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel: got %q, want %q", cfg.LogLevel, "info")
	}
}

func TestLoad_Overrides(t *testing.T) {
	t.Setenv("APP_NAME", "widgets")
	t.Setenv("LOG_LEVEL", "debug")

	cfg := Load()

	if cfg.AppName != "widgets" {
		t.Errorf("AppName: got %q, want %q", cfg.AppName, "widgets")
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel: got %q, want %q", cfg.LogLevel, "debug")
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name     string
		set      bool
		value    string
		fallback string
		want     string
	}{
		{name: "unset returns fallback", set: false, fallback: "fb", want: "fb"},
		{name: "empty returns fallback", set: true, value: "", fallback: "fb", want: "fb"},
		{name: "set returns value", set: true, value: "val", fallback: "fb", want: "val"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const key = "CONFIG_TEST_KEY"
			if tt.set {
				t.Setenv(key, tt.value)
			}
			if got := getEnv(key, tt.fallback); got != tt.want {
				t.Errorf("getEnv: got %q, want %q", got, tt.want)
			}
		})
	}
}
