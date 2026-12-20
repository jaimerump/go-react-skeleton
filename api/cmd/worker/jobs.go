package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

// job processes one message body. It is the worker's analogue of an HTTP
// handler: thin, and calling into a service (ADR 0001). Returning an error
// wrapped with errNonRetryable tells the loop the failure is permanent, so it
// drops the message instead of leaving it for SQS to redeliver.
type job func(ctx context.Context, body string) error

// errNonRetryable marks a failure that redelivery can't fix (a bad payload, an
// unknown job type). The loop deletes such messages rather than looping on a
// poison message; everything else is left for SQS to redeliver and eventually
// route to the DLQ. Keeping the classification here decouples the loop from any
// one service's sentinel errors.
var errNonRetryable = errors.New("non-retryable")

// registry maps an SQS message "type" attribute to the job that handles it.
// This is the worker's extension point: adding a job is implementing it against
// its service and registering it here under a new type name — the loop and
// dispatch in main.go never change.
func registry(logger *slog.Logger) map[string]job {
	greeter := greeting.NewService(logger)
	return map[string]job{
		"greeting": greetingJob(greeter, logger),
		// Add further job types alongside, e.g.:
		//   "welcome-email": welcomeEmailJob(mailer, logger),
	}
}

// greetingJob is the example job: it calls the greeting service and maps the
// service's ErrEmptyName sentinel to a non-retryable failure (an empty name
// will never succeed on redelivery).
func greetingJob(greeter *greeting.Service, logger *slog.Logger) job {
	return func(_ context.Context, body string) error {
		msg, err := greeter.Greet(body)
		if err != nil {
			if errors.Is(err, greeting.ErrEmptyName) {
				return errors.Join(errNonRetryable, err)
			}
			return err
		}
		logger.Info("job processed", "type", "greeting", "greeting", msg)
		return nil
	}
}
