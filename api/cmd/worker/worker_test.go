//go:build integration

// Integration test for the worker loop against a real SQS queue (LocalStack in
// dev). It is build-tagged so it stays out of default CI until the LocalStack
// compose wiring lands (#10). Run it with a LocalStack SQS endpoint available:
//
//	AWS_ENDPOINT_URL=http://localhost:4566 AWS_REGION=us-east-1 \
//	AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test \
//	go test -tags=integration ./cmd/worker
//
// The test provisions its own scratch queue, so it needs only the endpoint and
// credentials; it skips when AWS_ENDPOINT_URL is unset.
package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

func TestProcessBatch_Integration(t *testing.T) {
	if os.Getenv("AWS_ENDPOINT_URL") == "" {
		t.Skip("AWS_ENDPOINT_URL not set; needs a LocalStack SQS endpoint")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatalf("load aws config: %v", err)
	}
	client := sqs.NewFromConfig(awsCfg)

	// Provision a scratch queue so the test is self-contained.
	created, err := client.CreateQueue(ctx, &sqs.CreateQueueInput{
		QueueName: aws.String("worker-integration-test"),
	})
	if err != nil {
		t.Fatalf("create queue: %v", err)
	}
	queueURL := aws.ToString(created.QueueUrl)
	t.Cleanup(func() {
		_, _ = client.DeleteQueue(context.Background(), &sqs.DeleteQueueInput{QueueUrl: aws.String(queueURL)})
	})

	// Short-poll so the test doesn't wait the full long-poll window.
	receive := func() (int, error) {
		out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:            aws.String(queueURL),
			MaxNumberOfMessages: 10,
			WaitTimeSeconds:     1,
		})
		if err != nil {
			return 0, err
		}
		return len(out.Messages), nil
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	var greeted []string
	greeter := greeting.NewService(logger)
	handler := func(body string) error {
		msg, err := greeter.Greet(body)
		if err != nil {
			return err
		}
		greeted = append(greeted, msg)
		return nil
	}

	send := func(body string) {
		if _, err := client.SendMessage(ctx, &sqs.SendMessageInput{
			QueueUrl:    aws.String(queueURL),
			MessageBody: aws.String(body),
		}); err != nil {
			t.Fatalf("send message %q: %v", body, err)
		}
	}
	send("Ada") // valid -> processed and deleted
	send("   ") // whitespace -> ErrEmptyName, non-retryable, deleted

	// Drain the queue, retrying since SQS delivery is eventually consistent.
	total := 0
	deadline := time.Now().Add(15 * time.Second)
	for total < 2 && time.Now().Before(deadline) {
		n, err := processBatch(ctx, client, queueURL, handler, logger)
		if err != nil {
			t.Fatalf("processBatch: %v", err)
		}
		total += n
	}
	if total != 2 {
		t.Fatalf("received %d messages, want 2", total)
	}

	// The valid message produced a greeting.
	if len(greeted) != 1 || greeted[0] != "Hello, Ada!" {
		t.Errorf("greeted = %v, want [\"Hello, Ada!\"]", greeted)
	}

	// Both messages were deleted (valid + non-retryable), so the queue is empty.
	if n, err := receive(); err != nil {
		t.Fatalf("final receive: %v", err)
	} else if n != 0 {
		t.Errorf("queue not drained: %d messages remain", n)
	}
}
