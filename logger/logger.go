package logger

import (
	"context"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sirupsen/logrus"
)

// AsyncWriter wraps an io.Writer and processes log entries through a channel.
type AsyncWriter struct {
	out      io.Writer
	logChan  chan []byte
	doneChan chan struct{}
	wg       sync.WaitGroup
}

// NewAsyncWriter creates a new async writer.
func NewAsyncWriter(out io.Writer) *AsyncWriter {
	if out == nil {
		out = os.Stdout
	}
	aw := &AsyncWriter{
		out:      out,
		logChan:  make(chan []byte, 1000),
		doneChan: make(chan struct{}),
	}
	aw.wg.Add(1)
	go aw.process()
	return aw
}

// Write enqueues bytes to be written asynchronously.
func (aw *AsyncWriter) Write(p []byte) (n int, err error) {
	select {
	case <-aw.doneChan:
		return 0, io.ErrClosedPipe
	case aw.logChan <- p:
		return len(p), nil
	}
}

// process runs in a separate goroutine and writes buffered entries.
func (aw *AsyncWriter) process() {
	defer aw.wg.Done()
	for {
		select {
		case <-aw.doneChan:
			// Drain remaining entries
			for {
				select {
				case p := <-aw.logChan:
					aw.out.Write(p)
				default:
					return
				}
			}
		case p := <-aw.logChan:
			aw.out.Write(p)
		}
	}
}

// Close waits for all pending entries to be written and closes the writer.
func (aw *AsyncWriter) Close() error {
	close(aw.doneChan)
	aw.wg.Wait()
	return nil
}

// Logger wraps logrus with async logging and context support.
type Logger struct {
	logger          *logrus.Logger
	sequenceCounter int64
	uniqueID        string
	hostID          string
	asyncWriter     *AsyncWriter
	formatter       *CustomFormatter
}

// New creates a new Logger with async logging support.
func New(uniqueID string, output io.Writer) *Logger {
	if output == nil {
		output = os.Stdout
	}

	hostID := getHostID()
	asyncWriter := NewAsyncWriter(output)

	logger := logrus.New()
	logger.SetOutput(asyncWriter)
	logger.SetLevel(logrus.InfoLevel)

	formatter := &CustomFormatter{
		UniqueID: uniqueID,
		HostID:   hostID,
	}
	logger.SetFormatter(formatter)

	return &Logger{
		logger:      logger,
		uniqueID:    uniqueID,
		hostID:      hostID,
		asyncWriter: asyncWriter,
		formatter:   formatter,
	}
}

// incrementSequence returns the next sequence number.
func (l *Logger) incrementSequence() int64 {
	return atomic.AddInt64(&l.sequenceCounter, 1)
}

// log is a helper that updates sequence and logs at the given level.
func (l *Logger) log(ctx context.Context, level logrus.Level, message string, args ...interface{}) {
	l.formatter.SequenceNumber = l.incrementSequence()

	entry := l.logger.WithContext(ctx)
	switch level {
	case logrus.InfoLevel:
		entry.Infof(message, args...)
	case logrus.ErrorLevel:
		entry.Errorf(message, args...)
	case logrus.DebugLevel:
		entry.Debugf(message, args...)
	case logrus.WarnLevel:
		entry.Warnf(message, args...)
	case logrus.FatalLevel:
		entry.Fatalf(message, args...)
	case logrus.PanicLevel:
		entry.Panicf(message, args...)
	}
}

// Info logs at info level with context support.
func (l *Logger) Info(ctx context.Context, message string, args ...interface{}) {
	l.log(ctx, logrus.InfoLevel, message, args...)
}

// InfoNoCtx logs at info level without context.
func (l *Logger) InfoNoCtx(message string, args ...interface{}) {
	l.Info(context.Background(), message, args...)
}

// Error logs at error level with context support.
func (l *Logger) Error(ctx context.Context, message string, args ...interface{}) {
	l.log(ctx, logrus.ErrorLevel, message, args...)
}

// ErrorNoCtx logs at error level without context.
func (l *Logger) ErrorNoCtx(message string, args ...interface{}) {
	l.Error(context.Background(), message, args...)
}

// Debug logs at debug level with context support.
func (l *Logger) Debug(ctx context.Context, message string, args ...interface{}) {
	l.log(ctx, logrus.DebugLevel, message, args...)
}

// DebugNoCtx logs at debug level without context.
func (l *Logger) DebugNoCtx(message string, args ...interface{}) {
	l.Debug(context.Background(), message, args...)
}

// Warn logs at warn level with context support.
func (l *Logger) Warn(ctx context.Context, message string, args ...interface{}) {
	l.log(ctx, logrus.WarnLevel, message, args...)
}

// WarnNoCtx logs at warn level without context.
func (l *Logger) WarnNoCtx(message string, args ...interface{}) {
	l.Warn(context.Background(), message, args...)
}

// Fatal logs at fatal level with context support and exits.
func (l *Logger) Fatal(ctx context.Context, message string, args ...interface{}) {
	l.log(ctx, logrus.FatalLevel, message, args...)
}

// Panic logs at panic level with context support and panics.
func (l *Logger) Panic(ctx context.Context, message string, args ...interface{}) {
	l.log(ctx, logrus.PanicLevel, message, args...)
}

// PanicNoCtx logs at panic level without context.
func (l *Logger) PanicNoCtx(message string, args ...interface{}) {
	l.Panic(context.Background(), message, args...)
}

// SetLevel sets the log level.
func (l *Logger) SetLevel(level logrus.Level) {
	l.logger.SetLevel(level)
}

// Close gracefully shuts down the logger and async writer.
func (l *Logger) Close() error {
	// Give remaining logs a moment to flush
	time.Sleep(100 * time.Millisecond)
	return l.asyncWriter.Close()
}
