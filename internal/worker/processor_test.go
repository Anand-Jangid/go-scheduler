package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
	"github.com/google/uuid"
)

// stubExecutor is a mock executor returning a preconfigured error.
type stubExecutor struct {
	err   error
	calls int
}

func (e *stubExecutor) Execute(ctx context.Context, job model.Job) error {
	e.calls++
	return e.err
}

// fakeStateRepo records state transitions in memory.
type fakeStateRepo struct {
	completed []uuid.UUID
	failed    map[uuid.UUID]string
	retried   map[uuid.UUID]string
	retryAt   map[uuid.UUID]time.Time

	completeErr error
	failErr     error
	retryErr    error
}

func newFakeStateRepo() *fakeStateRepo {
	return &fakeStateRepo{
		failed:  map[uuid.UUID]string{},
		retried: map[uuid.UUID]string{},
		retryAt: map[uuid.UUID]time.Time{},
	}
}

func (r *fakeStateRepo) MarkJobCompleted(ctx context.Context, id uuid.UUID) error {
	if r.completeErr != nil {
		return r.completeErr
	}
	r.completed = append(r.completed, id)
	return nil
}

func (r *fakeStateRepo) MarkJobForRetry(ctx context.Context, id uuid.UUID, nextRunAt time.Time, executionError string) error {
	if r.retryErr != nil {
		return r.retryErr
	}
	r.retried[id] = executionError
	r.retryAt[id] = nextRunAt
	return nil
}

func (r *fakeStateRepo) MarkJobFailed(ctx context.Context, id uuid.UUID, executionError string) error {
	if r.failErr != nil {
		return r.failErr
	}
	r.failed[id] = executionError
	return nil
}

func newJob(attempt, max int16) model.Job {
	return model.Job{Id: uuid.New(), Name: "job", AttemptCount: attempt, MaxAttempts: max}
}

const (
	testBase = 100 * time.Millisecond
	testMax  = time.Second
)

func TestProcess_Success_MarksCompleted(t *testing.T) {
	exec := &stubExecutor{}
	repo := newFakeStateRepo()
	job := newJob(1, 3)

	if err := NewProcessor(exec, repo, testBase, testMax).Process(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exec.calls != 1 {
		t.Errorf("executor calls = %d, want 1", exec.calls)
	}
	if len(repo.completed) != 1 || repo.completed[0] != job.Id {
		t.Errorf("completed = %v, want [%s]", repo.completed, job.Id)
	}
	if len(repo.failed) != 0 || len(repo.retried) != 0 {
		t.Errorf("unexpected failed/retried: %v %v", repo.failed, repo.retried)
	}
}

func TestProcess_FailureWithAttemptsLeft_MarksForRetry(t *testing.T) {
	exec := &stubExecutor{err: errors.New("boom")}
	repo := newFakeStateRepo()
	job := newJob(1, 3)

	before := time.Now()
	if err := NewProcessor(exec, repo, testBase, testMax).Process(context.Background(), job); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	after := time.Now()

	if got := repo.retried[job.Id]; got != "boom" {
		t.Errorf("retry error = %q, want %q", got, "boom")
	}
	// Backoff for attempt 1 is jittered within [0, baseDelay).
	at := repo.retryAt[job.Id]
	if at.Before(before) || at.After(after.Add(testBase)) {
		t.Errorf("nextRunAt %v outside [%v, %v]", at, before, after.Add(testBase))
	}
	if len(repo.completed) != 0 || len(repo.failed) != 0 {
		t.Errorf("unexpected completed/failed: %v %v", repo.completed, repo.failed)
	}
}

func TestProcess_FailureAtMaxAttempts_MarksFailed(t *testing.T) {
	for _, attempt := range []int16{3, 4} { // at and beyond the limit
		exec := &stubExecutor{err: errors.New("fatal")}
		repo := newFakeStateRepo()
		job := newJob(attempt, 3)

		if err := NewProcessor(exec, repo, testBase, testMax).Process(context.Background(), job); err != nil {
			t.Fatalf("attempt %d: unexpected error: %v", attempt, err)
		}
		if got := repo.failed[job.Id]; got != "fatal" {
			t.Errorf("attempt %d: failed error = %q, want %q", attempt, got, "fatal")
		}
		if len(repo.retried) != 0 || len(repo.completed) != 0 {
			t.Errorf("attempt %d: unexpected retried/completed", attempt)
		}
	}
}

func TestProcess_RepositoryErrorsArePropagated(t *testing.T) {
	repoErr := errors.New("db down")
	tests := []struct {
		name string
		exec error
		job  model.Job
		set  func(*fakeStateRepo)
	}{
		{"complete", nil, newJob(1, 3), func(r *fakeStateRepo) { r.completeErr = repoErr }},
		{"fail", errors.New("x"), newJob(3, 3), func(r *fakeStateRepo) { r.failErr = repoErr }},
		{"retry", errors.New("x"), newJob(1, 3), func(r *fakeStateRepo) { r.retryErr = repoErr }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeStateRepo()
			tt.set(repo)
			err := NewProcessor(&stubExecutor{err: tt.exec}, repo, testBase, testMax).Process(context.Background(), tt.job)
			if !errors.Is(err, repoErr) {
				t.Errorf("err = %v, want wrapping %v", err, repoErr)
			}
		})
	}
}
