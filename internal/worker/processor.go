package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/Anand-Jangid/go-scheduler/internal/executor"
	"github.com/Anand-Jangid/go-scheduler/internal/model"
	"github.com/Anand-Jangid/go-scheduler/internal/repository"
	"github.com/Anand-Jangid/go-scheduler/internal/retry"
)


type Processor struct {
	executor 		executor.JobExecutor
	repository 		repository.JobStateRepository

	baseDelay		time.Duration
	maxDelay		time.Duration
}


func NewProcessor(
	executor executor.JobExecutor,
	repository repository.JobStateRepository,
	baseDelay time.Duration,
	maxDelay time.Duration,
) *Processor {
	return &Processor{
		executor: executor,
		repository: repository,
		baseDelay: baseDelay,
		maxDelay: maxDelay,
	}
}


func (p *Processor) Process(
	ctx context.Context,
	job model.Job,
) error {
	executionError := p.executor.Execute(ctx, job)
	if executionError == nil {
		if err := p.repository.MarkJobCompleted(ctx, job.Id); err != nil {
			return fmt.Errorf("Mark job completed: %w", err)
		}
		return nil
	}
	if job.AttemptCount >= job.MaxAttempts {
		// Mark job as failed
		if err := p.repository.MarkJobFailed(ctx, job.Id, executionError.Error()); err != nil {
			return fmt.Errorf("Mark job failed: %w", err)
		}
		return nil
	}

	// Mark job for retry
	nextRunAt := time.Now().Add(retry.CalculateBackoff(int(job.AttemptCount), p.baseDelay, p.maxDelay))
	if err := p.repository.MarkJobForRetry(ctx, job.Id, nextRunAt, executionError.Error()); err != nil {
		return fmt.Errorf("Mark job pending: %w", err)
	}
	return nil
}

