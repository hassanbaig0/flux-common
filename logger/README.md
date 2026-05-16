# Logger Package

A structured, async logger for Flux built on logrus with context support.

## Features

- **Custom Format**: Pipe-delimited format with sequence numbers, timestamps, host ID, goroutine ID, and more
- **Async Writing**: Logs are buffered and written in a separate goroutine to avoid blocking
- **Context Support**: Pass request ID, user ID, workflow ID, and other metadata through context
- **Structured Logging**: Full integration with logrus for filtering and extensibility

## Format

The logger outputs in this format:

```
[prefix]timestamp|sequence_uniqueId|level|hostId|threadId|fileName|lineNumber|functionName|message| 
```

Example:

```
[flux-gateway]2026-05-17 14:30:45.123|1_req-456|INFO|localhost|1|main.go|42|handleSubmit|Starting workflow submission| 
```

## Usage

### Basic Logging

```go
import "github.com/hassanbaig0/flux-common/logger"

func main() {
    // Create logger
    lg := logger.New("my-service", "instance-1", os.Stdout)
    defer lg.Close()

    ctx := context.Background()

    // Log at different levels
    lg.Info(ctx, "Service started")
    lg.Debug(ctx, "Debug info: %s", "details")
    lg.Warn(ctx, "Warning message")
    lg.Error(ctx, "Error message")
}
```

### With Context Metadata

```go
import "github.com/hassanbaig0/flux-common/logger"

func handleRequest(lg *logger.Logger) {
    ctx := context.Background()
    
    // Add context metadata
    ctx = logger.WithRequestID(ctx, "req-12345")
    ctx = logger.WithUserID(ctx, "user-789")
    ctx = logger.WithWorkflowID(ctx, "wf-456")

    lg.Info(ctx, "Processing request")
    lg.Debug(ctx, "Request details")
}
```

### Extracting Context Values

```go
requestID := logger.GetRequestID(ctx)
userID := logger.GetUserID(ctx)
workflowID := logger.GetWorkflowID(ctx)
```

## Log Levels

Supported log levels (in order of severity):

- `Info()` - Informational messages
- `Debug()` - Debug details
- `Warn()` - Warning messages
- `Error()` - Error messages
- `Fatal()` - Fatal error (exits the program)
- `Panic()` - Panic message (panics)

## Implementation Details

- **Async Writing**: Logs are queued in a buffered channel (1000 capacity) and written by a background goroutine
- **Sequence Numbers**: Automatically incremented for each log entry to track order
- **Goroutine ID**: Extracted from runtime stack trace
- **Caller Info**: File name, line number, and function name are automatically extracted
- **Context Integration**: Works seamlessly with Go's context package for passing request-scoped values

## Shutdown

Always defer `lg.Close()` to ensure all pending logs are flushed before the program exits:

```go
lg := logger.New("service", "instance", os.Stdout)
defer lg.Close()
```

This flushes any buffered log entries and cleanly shuts down the async writer.
