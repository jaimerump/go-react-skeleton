package greeting

import (
	"errors"
	"io"
	"log/slog"
	"testing"
)

// newTestService builds a Service with a logger that discards output, so tests
// don't spew JSON.
func newTestService() *Service {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewService(logger)
}

func TestGreet_Success(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain name", input: "Ada", want: "Hello, Ada!"},
		{name: "trims surrounding whitespace", input: "  Grace  ", want: "Hello, Grace!"},
		{name: "preserves inner spaces", input: "Ada Lovelace", want: "Hello, Ada Lovelace!"},
	}

	svc := newTestService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Greet(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Greet(%q): got %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestGreet_EmptyName(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty string", input: ""},
		{name: "whitespace only", input: "   "},
		{name: "tabs and newlines", input: "\t\n"},
	}

	svc := newTestService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Greet(tt.input)
			if !errors.Is(err, ErrEmptyName) {
				t.Errorf("Greet(%q): got error %v, want ErrEmptyName", tt.input, err)
			}
			if got != "" {
				t.Errorf("Greet(%q): got greeting %q, want empty string on error", tt.input, got)
			}
		})
	}
}
