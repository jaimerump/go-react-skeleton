// Command worker is the queue-processor entrypoint. It is a thin loop that
// consumes an AWS SQS queue (LocalStack in dev — see ADR 0003) and dispatches
// each message, by its "type" message attribute, to a registered job that calls
// into a service (ADR 0001). The jobs and their registry live in jobs.go; the
// loop here is job-agnostic.
//
// The loop long-polls ReceiveMessage, runs the job, and on success deletes the
// message. On a non-retryable failure (errNonRetryable — a bad payload or an
// unknown job type) it also deletes the message to avoid a poison loop; on any
// other error it leaves the message so SQS redelivers it after the visibility
// timeout and, after maxReceiveCount attempts, routes it to the DLQ.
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
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"

	"github.com/jaimerump/go-react-skeleton/api/internal/config"
	"github.com/jaimerump/go-react-skeleton/api/internal/logging"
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

	jobs := registry(logger)

	logger.Info("worker started", "queue", queueURL)
	for {
		if _, err := processBatch(ctx, client, queueURL, jobs, logger); err != nil {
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
// the job named by its "type" attribute. A message is deleted when its job
// succeeds or fails non-retryably (including an unknown type); any other job
// error leaves the message for SQS to redeliver. It returns the number of
// messages received.
func processBatch(ctx context.Context, client *sqs.Client, queueURL string, jobs map[string]job, logger *slog.Logger) (int, error) {
	out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:              aws.String(queueURL),
		MaxNumberOfMessages:   10,
		WaitTimeSeconds:       20,
		MessageAttributeNames: []string{"type"},
	})
	if err != nil {
		return 0, err
	}

	for _, msg := range out.Messages {
		jobType := messageType(msg)
		handler, ok := jobs[jobType]
		if !ok {
			// Unknown type: no handler will ever accept it, so drop it.
			logger.Warn("job dropped: unknown type", "type", jobType)
			deleteMessage(ctx, client, queueURL, msg.ReceiptHandle, logger)
			continue
		}

		err := handler(ctx, aws.ToString(msg.Body))
		switch {
		case err == nil:
			deleteMessage(ctx, client, queueURL, msg.ReceiptHandle, logger)
		case errors.Is(err, errNonRetryable):
			logger.Warn("job dropped: non-retryable", "type", jobType, "error", err)
			deleteMessage(ctx, client, queueURL, msg.ReceiptHandle, logger)
		default:
			// Leave the message; SQS redelivers and eventually routes to the DLQ.
			logger.Error("job failed: will retry", "type", jobType, "error", err)
		}
	}
	return len(out.Messages), nil
}

// messageType reads the "type" message attribute used to route a message to its
// job; it returns "" when absent (which dispatches to no handler).
func messageType(msg types.Message) string {
	if attr, ok := msg.MessageAttributes["type"]; ok && attr.StringValue != nil {
		return *attr.StringValue
	}
	return ""
}

func deleteMessage(ctx context.Context, client *sqs.Client, queueURL string, receiptHandle *string, logger *slog.Logger) {
	if _, err := client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(queueURL),
		ReceiptHandle: receiptHandle,
	}); err != nil {
		logger.Error("worker: delete message", "error", err)
	}
}
