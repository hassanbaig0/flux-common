package logger

import (
	"context"
)

// Context key type for logger fields
type contextKey string

const (
	// ContextKeyRequestID is the key for storing request ID in context
	ContextKeyRequestID contextKey = "request_id"
	// ContextKeyUserID is the key for storing user ID in context
	ContextKeyUserID contextKey = "user_id"
	// ContextKeyWorkflowID is the key for storing workflow ID in context
	ContextKeyWorkflowID contextKey = "workflow_id"
)

// WithRequestID returns a new context with the request ID set.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, ContextKeyRequestID, requestID)
}

// WithUserID returns a new context with the user ID set.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, ContextKeyUserID, userID)
}

// WithWorkflowID returns a new context with the workflow ID set.
func WithWorkflowID(ctx context.Context, workflowID string) context.Context {
	return context.WithValue(ctx, ContextKeyWorkflowID, workflowID)
}

// GetRequestID extracts the request ID from context.
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(ContextKeyRequestID); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

// GetUserID extracts the user ID from context.
func GetUserID(ctx context.Context) string {
	if v := ctx.Value(ContextKeyUserID); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

// GetWorkflowID extracts the workflow ID from context.
func GetWorkflowID(ctx context.Context) string {
	if v := ctx.Value(ContextKeyWorkflowID); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}
