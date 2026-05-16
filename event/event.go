package event

import "time"

// Type represents a Flux event type.
type Type string

const (
	WorkflowSubmitted Type = "WorkflowSubmitted"
	WorkflowCompleted Type = "WorkflowCompleted"
	WorkflowFailed    Type = "WorkflowFailed"
	WorkflowCancelled Type = "WorkflowCancelled"

	StepStarted   Type = "StepStarted"
	StepCompleted Type = "StepCompleted"
	StepFailed    Type = "StepFailed"
	StepRetrying  Type = "StepRetrying"

	TaskClaimed Type = "TaskClaimed"
	TaskExpired Type = "TaskExpired"
)

// Event is the envelope for all events published on the bus.
type Event struct {
	ID         string    `json:"id"`
	Type       Type      `json:"type"`
	WorkflowID string    `json:"workflow_id"`
	StepName   string    `json:"step_name,omitempty"`
	WorkerID   string    `json:"worker_id,omitempty"`
	Payload    any       `json:"payload,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}
