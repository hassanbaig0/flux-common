package store

import (
	"time"

	"gorm.io/datatypes"
)

// GORM-backed models for the state-store domain. These are placed in
// `common` so all services share the same canonical definitions.

type Workflow struct {
	ID             string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name           string         `gorm:"not null"`
	Input          datatypes.JSON `gorm:"type:jsonb;not null"`
	Status         string         `gorm:"not null;default:pending"`
	IdempotencyKey *string        `gorm:"uniqueIndex"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type WorkflowEvent struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	WorkflowID string `gorm:"type:uuid;not null;index"`
	EventType  string `gorm:"not null"`
	StepName   *string
	WorkerID   *string        `gorm:"type:uuid"`
	Payload    datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt  time.Time
}

type Task struct {
	ID             int64      `gorm:"primaryKey;autoIncrement"`
	WorkflowID     string     `gorm:"type:uuid;not null;index"`
	StepName       string     `gorm:"not null"`
	Status         string     `gorm:"not null;default:pending"`
	Attempt        int        `gorm:"not null;default:1"`
	WorkerID       *string    `gorm:"type:uuid"`
	LeaseExpiresAt *time.Time `gorm:"index"`
	CreatedAt      time.Time
}

type StepResult struct {
	IdempotencyKey string         `gorm:"primaryKey"`
	Result         datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt      time.Time
}
