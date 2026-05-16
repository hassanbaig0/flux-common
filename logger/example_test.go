package logger

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLoggerExampleUsage demonstrates how to use the logger with context.
func TestLoggerExampleUsage(t *testing.T) {
	// Create a new logger
	lg := New("unique-123", os.Stdout)
	defer lg.Close()

	// Create a context with logging metadata
	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-456")
	ctx = WithWorkflowID(ctx, "wf-789")

	// Log messages at different levels
	lg.Info(ctx, "Starting workflow submission")
	lg.Debug(ctx, "Debug: request details: %s", "some_detail")
	lg.Warn(ctx, "Warning: retrying operation")
	lg.Error(ctx, "Error: failed to connect to database")

	// Close gracefully to flush remaining logs
	lg.Close()
	t.Log("Logger example usage completed")
}

// TestLoggerAsyncWriting tests that logger uses async writing.
func TestLoggerAsyncWriting(t *testing.T) {
	lg := New("test-id", os.Stdout)
	defer lg.Close()

	ctx := context.Background()

	// Log multiple entries rapidly
	for i := 0; i < 100; i++ {
		lg.Info(ctx, "Log entry %d", i)
	}

	// Give async writer time to process
	time.Sleep(500 * time.Millisecond)
	t.Log("Async logging test completed")
}

// TestLoggerWithContext tests context-based logging.
func TestLoggerWithContext(t *testing.T) {
	lg := New("ctx-123", os.Stdout)
	defer lg.Close()

	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-001")
	ctx = WithUserID(ctx, "user-001")
	ctx = WithWorkflowID(ctx, "workflow-001")

	lg.Info(ctx, "Processing request for user")
	lg.Debug(ctx, "Context values: req=%s, user=%s, wf=%s",
		GetRequestID(ctx), GetUserID(ctx), GetWorkflowID(ctx))

	t.Log("Context logging test completed")
}
