package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
)

var (
	ErrorNotFound = errors.New("job not found")
	ErrorAlreadyExists = errors.New("job already exists")
)

type JobRepository interface {
	Create(ctx context.Context, job model.Job) error
	GetById(ctx context.Context, id uuid.UUID) (model.Job, error)
	GetAll(ctx context.Context) ([] model.Job, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ClaimPendingJobs(ctx context.Context, limit int32) ([]model.Job, error)
}

