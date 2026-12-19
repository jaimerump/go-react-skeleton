// Command worker is the queue-processor entrypoint. It is a thin loop that
// consumes an AWS SQS queue (LocalStack in dev — see ADR 0003) and dispatches
// each message to a job handler that calls into a service (ADR 0001).
//
// The loop long-polls ReceiveMessage, runs the job, and on success deletes the
// message. On a non-retryable failure (a service sentinel error) it also
// deletes the message to avoid a poison loop; on any other error it leaves the
// message so SQS redelivers it after the visibility timeout and, after
// maxReceiveCount attempts, routes it to the DLQ.
//
// Only env vars differ between dev and prod: the AWS SDK reads AWS_ENDPOINT_URL,
// credentials, and region from the environment, so no code branches on it.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/jaimerump/go-react-skeleton/api/internal/config"
	"github.com/jaimerump/go-react-skeleton/api/internal/logging"
	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg.LogLevel)

	queueURL := os.Getenv("QUEUE_URL")
	if queueURL == "" {
		logger.Error("worker requires QUEUE_URL")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		logger.Error("worker: load aws config", "error", err)
		os.Exit(1)
	}
	client := sqs.NewFromConfig(awsCfg)

	greeter := greeting.NewService(logger)
	handler := func(body string) error {
		msg, err := greeter.Greet(body)
		if err != nil {
			return err
		}
		logger.Info("job processed", "greeting", msg)
		return nil
	}

	logger.Info("worker started", "queue", queueURL)
	for {
		if _, err := processBatch(ctx, client, queueURL, handler, logger); err != nil {
			if ctx.Err() != nil {
				break
			}
			logger.Error("worker: receive", "error", err)
		}
		if ctx.Err() != nil {
			break
		}
	}
	logger.Info("worker shutting down")
}

// processBatch long-polls the queue once and dispatches each received message to
// handler. A message is deleted when the handler succeeds or returns the
// non-retryable ErrEmptyName sentinel; any other handler error leaves the
// message for SQS to redeliver. It returns the number of messages received.
func processBatch(ctx context.Context, client *sqs.Client, queueURL string, handler func(string) error, logger *slog.Logger) (int, error) {
	out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(queueURL),
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     20,
	})
	if err != nil {
		return 0, err
	}

	for _, msg := range out.Messages {
		err := handler(aws.ToString(msg.Body))
		switch {
		case err == nil:
			deleteMessage(ctx, client, queueURL, msg.ReceiptHandle, logger)
		case errors.Is(err, greeting.ErrEmptyName):
			// Non-retryable: redelivery would never succeed, so drop it.
			logger.Warn("job dropped: non-retryable", "error", err)
			deleteMessage(ctx, client, queueURL, msg.ReceiptHandle, logger)
		default:
			// Leave the message; SQS redelivers and eventually routes to the DLQ.
			logger.Error("job failed: will retry", "error", err)
		}
	}
	return len(out.Messages), nil
}

func deleteMessage(ctx context.Context, client *sqs.Client, queueURL string, receiptHandle *string, logger *slog.Logger) {
	if _, err := client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(queueURL),
		ReceiptHandle: receiptHandle,
	}); err != nil {
		logger.Error("worker: delete message", "error", err)
	}
}
