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
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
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

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	jobs := registry(logger)

	send := func(jobType, body string) {
		if _, err := client.SendMessage(ctx, &sqs.SendMessageInput{
			QueueUrl:    aws.String(queueURL),
			MessageBody: aws.String(body),
			MessageAttributes: map[string]types.MessageAttributeValue{
				"type": {DataType: aws.String("String"), StringValue: aws.String(jobType)},
			},
		}); err != nil {
			t.Fatalf("send message (%s, %q): %v", jobType, body, err)
		}
	}
	send("greeting", "Ada") // known type, valid    -> processed, deleted
	send("greeting", "   ") // known type, empty     -> non-retryable, deleted
	send("unknown", "x")    // unknown type          -> dropped, deleted

	// Drain the queue, retrying since SQS delivery is eventually consistent.
	total := 0
	deadline := time.Now().Add(15 * time.Second)
	for total < 3 && time.Now().Before(deadline) {
		n, err := processBatch(ctx, client, queueURL, jobs, logger)
		if err != nil {
			t.Fatalf("processBatch: %v", err)
		}
		total += n
	}
	if total != 3 {
		t.Fatalf("received %d messages, want 3", total)
	}

	// Success, non-retryable, and unknown-type all delete, so the queue drains.
	out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(queueURL),
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     1,
	})
	if err != nil {
		t.Fatalf("final receive: %v", err)
	}
	if len(out.Messages) != 0 {
		t.Errorf("queue not drained: %d messages remain", len(out.Messages))
	}
}
