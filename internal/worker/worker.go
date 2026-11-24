package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
)


type JobClaimer interface {
	ClaimPendingJobs(
		ctx context.Context,
		limit int32,
	) ([]model.Job, error)
}

type Worker struct{
	repository 		JobClaimer
	processor 		*Processor
	batchSize		int32
	concurrency		int
	pollInterval	time.Duration
}

func NewWorker(
	repository JobClaimer,
	processor *Processor,
	batchSize int32,
	concurrency int,
	pollInterval time.Duration,
) *Worker{
	return &Worker{
		repository: repository,
		processor: processor,
		batchSize: batchSize,
		concurrency: concurrency,
		pollInterval: pollInterval,
	}
}


func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	log.Printf("Worker Started")

	for {
		if err := ctx.Err(); err != nil {
			log.Println("Worker Stopping")
			return nil
		}

		if err := w.pollAndProcess(ctx); err != nil {
			log.Printf("Worker polling failed: %v", err)
		}

		select {
        case <-ctx.Done():
            log.Println("Worker stopped")
            return nil
		
        case <-ticker.C:
            // Poll again.
        }
	}
}

func (w *Worker) pollAndProcess(ctx context.Context) error {
	limit := w.batchSize
	if limit > int32(w.concurrency) {
		limit = int32(w.concurrency)
	}

	jobs, err := w.repository.ClaimPendingJobs(ctx, limit)
	if err != nil {
		return err
	}

	if len(jobs) == 0 {
		return nil
	}

	log.Printf("Claimed pending jobs: %d", len(jobs))

	var wg sync.WaitGroup

	for _, job := range jobs {
		wg.Add(1)

		go func(job model.Job) {
			defer wg.Done()

			if err := w.processor.Process(ctx, job); err != nil {
				log.Printf(
					"Failed to process job %s: %v",
					job.Id,
					err,
				)
			}
		}(job)
	}

	wg.Wait()
	return nil
}