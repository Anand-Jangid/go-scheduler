package model

import (
	"time"
	"github.com/google/uuid"
)

type Job struct {
	Id			uuid.UUID		`json:"id"`
	Name		string		`json:"name"`
	Payload		string		`json:"payload"`
	ScheduledAt	time.Time	`json:"scheduled_at"`
	CreatedAt	time.Time	`json:"created_at"`
}