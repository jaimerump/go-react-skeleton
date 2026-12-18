// Package greeting is the example service for this skeleton. It demonstrates
// the service-layer convention from ADR 0001: a plain struct built with its
// dependencies injected, containing pure business logic with no transport
// awareness, and exposing a sentinel error for a condition callers must
// distinguish. Real services copy this shape.
package greeting

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// ErrEmptyName is returned when Greet is called with a blank name. It is a
// sentinel so callers can distinguish it with errors.Is: the API layer can map
// it to a 400 and the worker can treat it as non-retryable (see ADR 0001).
var ErrEmptyName = errors.New("greeting: name must not be empty")

// Service produces greetings. Construct it with NewService.
type Service struct {
	logger *slog.Logger
}

// NewService builds a greeting Service with its dependencies injected. The
// logger is required per the ADR 0001 convention of injecting a *slog.Logger
// into services.
func NewService(logger *slog.Logger) *Service {
	return &Service{logger: logger}
}

// Greet returns a greeting for name. Surrounding whitespace is trimmed; a name
// that is empty or only whitespace yields ErrEmptyName and no greeting.
func (s *Service) Greet(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrEmptyName
	}
	s.logger.Debug("greeting generated", "name", name)
	return fmt.Sprintf("Hello, %s!", name), nil
}
