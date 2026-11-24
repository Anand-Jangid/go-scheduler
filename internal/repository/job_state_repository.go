package repository

import (
	"context"
	"time"
	"github.com/google/uuid"
)

type JobStateRepository interface{
	MarkJobCompleted(ctx context.Context, id uuid.UUID) error
	
	MarkJobForRetry(
	    ctx context.Context,
	    id uuid.UUID,
	    nextRunAt time.Time,
	    executionError string,
	) error
	
	MarkJobFailed(
	    ctx context.Context,
	    id uuid.UUID,
	    executionError string,
	) error
}