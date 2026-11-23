package service

import (
	"context"
	"errors"
	"time"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
	"github.com/Anand-Jangid/go-scheduler/internal/repository"
	"github.com/google/uuid"
)

type JobService struct {
	repo 		repository.JobRepository
}


func NewJobService(repo repository.JobRepository) *JobService {
	return &JobService{
		repo: repo,
	}
}

func (s *JobService) CreateJob(ctx context.Context, name, payload string, scheduledAt time.Time) (model.Job, error) {
	if scheduledAt.IsZero() {
		return model.Job{}, errors.New("job name is required")
	}

	if scheduledAt.Before(time.Now()) {
		return model.Job{}, errors.New("Schedule time cannot be in past")
	}

	id, err := uuid.NewV7()

	if err != nil {
		return model.Job{}, errors.New("Internal Server Error")
	}
	
	job := model.Job {
		Id: id,
		Name: name,
		Payload: payload,
		ScheduledAt: scheduledAt,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, job); err != nil {
		return model.Job{}, err
	}

	return job, nil
}

func (s *JobService) GetJob(ctx context.Context, id uuid.UUID) (model.Job, error) {
	return s.repo.GetById(ctx, id)
}


func (s *JobService) GetAllJobs(ctx context.Context) ([]model.Job, error) {
	return s.repo.GetAll(ctx)
}

func (s *JobService) DeleteJob(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *JobService) ClaimPendingJobs(ctx context.Context, limit int32) ([]model.Job, error) {
    if limit <= 0 {
        return nil, errors.New("limit must be greater than zero")
    }

    return s.repo.ClaimPendingJobs(ctx, limit)
}