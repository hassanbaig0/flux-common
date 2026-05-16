package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/sirupsen/logrus"
)

// CustomFormatter implements logrus.Formatter with the specified pipe-delimited format.
type CustomFormatter struct {
	SequenceNumber   int64
	UniqueID         string
	HostID           string
	DisableTimestamp bool
}

// Format implements the logrus.Formatter interface.
func (f *CustomFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format("2006-01-02 15:04:05.000")
	level := strings.ToUpper(entry.Level.String())

	// Extract caller information
	fileName := "unknown"
	lineNumber := 0
	functionName := "unknown"

	// Try to get the caller - we skip several frames to get out of logrus
	for depth := 2; depth < 15; depth++ {
		pc, file, line, ok := runtime.Caller(depth)
		if !ok {
			break
		}
		// Skip logrus internal frames and logger package frames
		if strings.Contains(file, "sirupsen/logrus") || strings.Contains(file, "common/logger") {
			continue
		}
		fileName = filepath.Base(file)
		lineNumber = line
		if f := runtime.FuncForPC(pc); f != nil {
			functionName = f.Name()
			// Extract just the function name without the package
			if idx := strings.LastIndex(functionName, "."); idx != -1 {
				functionName = functionName[idx+1:]
			}
		}
		break
	}

	// Get thread ID (goroutine ID)
	threadID := getGoroutineID()

	// Build the format string:
	// timestamp|sequence_uniqueId|level|hostId|threadId|fileName|lineNumber|functionName|"message"|
	msg := fmt.Sprintf("%s|%d_%s|%s|%s|%s|%s|%d|%s|\"%s\"| \n",
		timestamp,
		f.SequenceNumber,
		f.UniqueID,
		level,
		f.HostID,
		threadID,
		fileName,
		lineNumber,
		functionName,
		entry.Message,
	)

	return []byte(msg), nil
}

// getGoroutineID returns the current goroutine ID as a string.
func getGoroutineID() string {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	stackStr := string(b)
	// Extract goroutine ID from stack trace
	fields := strings.Fields(stackStr)
	if len(fields) >= 2 {
		return fields[1]
	}
	return "0"
}

// getHostID returns the hostname or falls back to "localhost".
func getHostID() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "localhost"
	}
	return hostname
}
