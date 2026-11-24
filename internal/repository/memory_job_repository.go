package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
)

type MemoryJobRepository struct {
	mu   sync.RWMutex
	jobs map[uuid.UUID]model.Job
}

// MarkJobCompleted implements [JobRepository].
func (r *MemoryJobRepository) MarkJobCompleted(ctx context.Context, id uuid.UUID) error {
	panic("unimplemented")
}

// MarkJobFailed implements [JobRepository].
func (r *MemoryJobRepository) MarkJobFailed(ctx context.Context, id uuid.UUID, executionError string) error {
	panic("unimplemented")
}

// MarkJobForRetry implements [JobRepository].
func (r *MemoryJobRepository) MarkJobForRetry(ctx context.Context, id uuid.UUID, nextRunAt time.Time, executionError string) error {
	panic("unimplemented")
}

func NewMemoryRepository() *MemoryJobRepository {
	return &MemoryJobRepository{
		jobs: make(map[uuid.UUID]model.Job),
	}
}

func (r *MemoryJobRepository) Create(ctx context.Context, job model.Job) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.jobs[job.Id]; exists {
		return ErrorAlreadyExists
	}

	r.jobs[job.Id] = job
	return nil
}

func (r *MemoryJobRepository) GetById(ctx context.Context, id uuid.UUID) (model.Job, error) {
	if err := ctx.Err(); err != nil {
		return model.Job{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	job, exists := r.jobs[id]

	if !exists {
		return model.Job{}, ErrorNotFound
	}

	return job, nil
}

func (r *MemoryJobRepository) GetAll(ctx context.Context) ([]model.Job, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	jobs := make([]model.Job, 0, len(r.jobs))

	for _, job := range r.jobs {
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (r *MemoryJobRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.jobs[id]; !exists {
		return ErrorNotFound
	}

	delete(r.jobs, id)
	return nil
}

func (r *MemoryJobRepository) ClaimPendingJobs(ctx context.Context, limit int32) ([]model.Job, error) {
	return nil, fmt.Errorf("Method not implemented")
}

// Compile-time check that the implementation satisfies the interface.
var _ JobRepository = (*MemoryJobRepository)(nil)
