package model

import (
	"time"
	"github.com/google/uuid"
)

type Job struct {
	Id			uuid.UUID		`json:"id"`
	Name		string			`json:"name"`
	Payload		string			`json:"payload"`
	ScheduledAt	time.Time		`json:"scheduled_at"`
	CreatedAt	time.Time		`json:"created_at"`
	Status       string         `json:"status"`
	AttemptCount int16          `json:"attempt_count"`
	MaxAttempts  int16          `json:"max_attempts"`
	RunAt        time.Time		`json:"run_at"`
	LastError    string         `json:"last_error"`
	StartedAt    time.Time 		`json:"started_at"`
	CompletedAt  time.Time 		`json:"completed_at"`
	UpdatedAt    time.Time 		`json:"updated_at"`
}
