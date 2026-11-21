package repository

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
)

func newJob(name string) model.Job {
	now := time.Now().UTC().Truncate(time.Second)
	return model.Job{
		Id:          uuid.New(),
		Name:        name,
		Payload:     "payload-" + name,
		ScheduledAt: now.Add(time.Hour),
		CreatedAt:   now,
	}
}

func canceledCtx() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestCreateAndGetById(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	job := newJob("a")

	if err := repo.Create(ctx, job); err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	got, err := repo.GetById(ctx, job.Id)
	if err != nil {
		t.Fatalf("GetById: unexpected error: %v", err)
	}
	if got != job {
		t.Errorf("GetById = %+v, want %+v", got, job)
	}
}

func TestCreateDuplicate(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	job := newJob("a")

	if err := repo.Create(ctx, job); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	if err := repo.Create(ctx, job); !errors.Is(err, ErrorAlreadyExists) {
		t.Errorf("duplicate Create error = %v, want %v", err, ErrorAlreadyExists)
	}
}

func TestGetByIdNotFound(t *testing.T) {
	repo := NewMemoryRepository()

	_, err := repo.GetById(context.Background(), uuid.New())
	if !errors.Is(err, ErrorNotFound) {
		t.Errorf("error = %v, want %v", err, ErrorNotFound)
	}
}

func TestGetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("empty returns non-nil empty slice", func(t *testing.T) {
		repo := NewMemoryRepository()
		jobs, err := repo.GetAll(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if jobs == nil || len(jobs) != 0 {
			t.Errorf("got %v, want empty non-nil slice", jobs)
		}
	})

	t.Run("returns all created jobs", func(t *testing.T) {
		repo := NewMemoryRepository()
		want := map[uuid.UUID]model.Job{}
		for _, n := range []string{"a", "b", "c"} {
			j := newJob(n)
			want[j.Id] = j
			if err := repo.Create(ctx, j); err != nil {
				t.Fatalf("Create: %v", err)
			}
		}

		jobs, err := repo.GetAll(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(jobs) != len(want) {
			t.Fatalf("len = %d, want %d", len(jobs), len(want))
		}
		for _, j := range jobs {
			if w, ok := want[j.Id]; !ok || w != j {
				t.Errorf("unexpected job %+v", j)
			}
		}
	})

	t.Run("mutating result does not affect repository", func(t *testing.T) {
		repo := NewMemoryRepository()
		j := newJob("a")
		_ = repo.Create(ctx, j)

		jobs, _ := repo.GetAll(ctx)
		jobs[0].Name = "mutated"

		got, _ := repo.GetById(ctx, j.Id)
		if got.Name != "a" {
			t.Errorf("stored name = %q, want %q", got.Name, "a")
		}
	})
}

func TestDelete(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	job := newJob("a")
	_ = repo.Create(ctx, job)

	if err := repo.Delete(ctx, job.Id); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if _, err := repo.GetById(ctx, job.Id); !errors.Is(err, ErrorNotFound) {
		t.Errorf("GetById after delete error = %v, want %v", err, ErrorNotFound)
	}
	if err := repo.Delete(ctx, job.Id); !errors.Is(err, ErrorNotFound) {
		t.Errorf("second Delete error = %v, want %v", err, ErrorNotFound)
	}
	// Id can be reused after deletion.
	if err := repo.Create(ctx, job); err != nil {
		t.Errorf("re-Create after delete: %v", err)
	}
}

func TestCanceledContext(t *testing.T) {
	repo := NewMemoryRepository()
	job := newJob("a")
	_ = repo.Create(context.Background(), job)
	ctx := canceledCtx()

	if err := repo.Create(ctx, newJob("b")); !errors.Is(err, context.Canceled) {
		t.Errorf("Create error = %v, want context.Canceled", err)
	}
	if _, err := repo.GetById(ctx, job.Id); !errors.Is(err, context.Canceled) {
		t.Errorf("GetById error = %v, want context.Canceled", err)
	}
	if _, err := repo.GetAll(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("GetAll error = %v, want context.Canceled", err)
	}
	if err := repo.Delete(ctx, job.Id); !errors.Is(err, context.Canceled) {
		t.Errorf("Delete error = %v, want context.Canceled", err)
	}

	// Canceled calls must not have changed state.
	jobs, _ := repo.GetAll(context.Background())
	if len(jobs) != 1 {
		t.Errorf("len = %d, want 1", len(jobs))
	}
}

func TestConcurrentAccess(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	const n = 100

	ids := make([]uuid.UUID, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		j := newJob("c")
		ids[i] = j.Id
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := repo.Create(ctx, j); err != nil {
				t.Errorf("Create: %v", err)
			}
			_, _ = repo.GetAll(ctx)
			_, _ = repo.GetById(ctx, j.Id)
		}()
	}
	wg.Wait()

	jobs, _ := repo.GetAll(ctx)
	if len(jobs) != n {
		t.Fatalf("len = %d, want %d", len(jobs), n)
	}

	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := repo.Delete(ctx, id); err != nil {
				t.Errorf("Delete: %v", err)
			}
		}()
	}
	wg.Wait()

	jobs, _ = repo.GetAll(ctx)
	if len(jobs) != 0 {
		t.Errorf("len after deletes = %d, want 0", len(jobs))
	}
}

// Compile-time check that the implementation satisfies the interface.
var _ JobRepository = (*MemoryJobRepository)(nil)
