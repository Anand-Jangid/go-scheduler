package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/Anand-Jangid/go-scheduler/db/sqlc"
)

// fakeQuerier is an in-memory db.Querier, so PostgresJobRepository can be
// unit tested without a database.
type fakeQuerier struct {
	jobs map[[16]byte]db.Job
	err  error
}

// MarkJobCompleted implements [sqlc.Querier].
func (f *fakeQuerier) MarkJobCompleted(ctx context.Context, id pgtype.UUID) error {
	panic("unimplemented")
}

// MarkJobFailed implements [sqlc.Querier].
func (f *fakeQuerier) MarkJobFailed(ctx context.Context, arg db.MarkJobFailedParams) error {
	panic("unimplemented")
}

// MarkJobForRetry implements [sqlc.Querier].
func (f *fakeQuerier) MarkJobForRetry(ctx context.Context, arg db.MarkJobForRetryParams) error {
	panic("unimplemented")
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{jobs: map[[16]byte]db.Job{}}
}

func (f *fakeQuerier) CreateJob(_ context.Context, arg db.CreateJobParams) (db.Job, error) {
	if f.err != nil {
		return db.Job{}, f.err
	}
	j := db.Job{
		ID:          arg.ID,
		Name:        arg.Name,
		Payload:     arg.Payload,
		ScheduledAt: arg.ScheduledAt,
		CreatedAt:   arg.CreatedAt,
		Status:      "pending",
		MaxAttempts: 5,
	}
	f.jobs[arg.ID.Bytes] = j
	return j, nil
}

func (f *fakeQuerier) GetJobByID(_ context.Context, id pgtype.UUID) (db.Job, error) {
	if f.err != nil {
		return db.Job{}, f.err
	}
	j, ok := f.jobs[id.Bytes]
	if !ok {
		return db.Job{}, pgx.ErrNoRows
	}
	return j, nil
}

func (f *fakeQuerier) GetAllJobs(_ context.Context) ([]db.Job, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]db.Job, 0, len(f.jobs))
	for _, j := range f.jobs {
		out = append(out, j)
	}
	return out, nil
}

func (f *fakeQuerier) DeleteJob(_ context.Context, id pgtype.UUID) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	if _, ok := f.jobs[id.Bytes]; !ok {
		return 0, nil
	}
	delete(f.jobs, id.Bytes)
	return 1, nil
}

// ClaimingPendingJobs is not used by PostgresJobRepository yet; it only exists
// so the fake satisfies db.Querier.
func (f *fakeQuerier) ClaimingPendingJobs(_ context.Context, _ int32) ([]db.Job, error) {
	return nil, f.err
}

var _ db.Querier = (*fakeQuerier)(nil)

func TestPostgresRepo_CreateAndGetById_RoundTrip(t *testing.T) {
	repo := NewPostgresJobRepository(newFakeQuerier())
	ctx := context.Background()
	job := newJob("a")

	if err := repo.Create(ctx, job); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := repo.GetById(ctx, job.Id)
	if err != nil {
		t.Fatalf("GetById: %v", err)
	}
	if got.Id != job.Id || got.Name != job.Name || got.Payload != job.Payload ||
		!got.ScheduledAt.Equal(job.ScheduledAt) || !got.CreatedAt.Equal(job.CreatedAt) {
		t.Fatalf("round trip mismatch:\n got  %+v\n want %+v", got, job)
	}
}

func TestPostgresRepo_CreateSetsValidPgTypes(t *testing.T) {
	fq := newFakeQuerier()
	repo := NewPostgresJobRepository(fq)
	job := newJob("a")

	if err := repo.Create(context.Background(), job); err != nil {
		t.Fatalf("Create: %v", err)
	}
	stored := fq.jobs[job.Id]
	if !stored.ID.Valid || !stored.ScheduledAt.Valid || !stored.CreatedAt.Valid {
		t.Fatalf("expected Valid=true on all pgtype fields, got %+v", stored)
	}
}

func TestPostgresRepo_GetById_NotFound(t *testing.T) {
	repo := NewPostgresJobRepository(newFakeQuerier())
	_, err := repo.GetById(context.Background(), newJob("x").Id)
	if !errors.Is(err, ErrorNotFound) {
		t.Fatalf("want ErrorNotFound, got %v", err)
	}
}

func TestPostgresRepo_GetAll(t *testing.T) {
	repo := NewPostgresJobRepository(newFakeQuerier())
	ctx := context.Background()
	for _, n := range []string{"a", "b", "c"} {
		if err := repo.Create(ctx, newJob(n)); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}
	jobs, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(jobs) != 3 {
		t.Fatalf("want 3 jobs, got %d", len(jobs))
	}
}

func TestPostgresRepo_Delete(t *testing.T) {
	repo := NewPostgresJobRepository(newFakeQuerier())
	ctx := context.Background()
	job := newJob("a")
	_ = repo.Create(ctx, job)

	if err := repo.Delete(ctx, job.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := repo.Delete(ctx, job.Id); !errors.Is(err, ErrorNotFound) {
		t.Fatalf("second Delete: want ErrorNotFound, got %v", err)
	}
}

func TestPostgresRepo_PropagatesQuerierErrors(t *testing.T) {
	boom := errors.New("boom")
	fq := newFakeQuerier()
	fq.err = boom
	repo := NewPostgresJobRepository(fq)
	ctx := context.Background()
	id := newJob("a").Id

	if err := repo.Create(ctx, newJob("a")); !errors.Is(err, boom) {
		t.Errorf("Create: want boom, got %v", err)
	}
	if _, err := repo.GetById(ctx, id); !errors.Is(err, boom) {
		t.Errorf("GetById: want boom, got %v", err)
	}
	if _, err := repo.GetAll(ctx); !errors.Is(err, boom) {
		t.Errorf("GetAll: want boom, got %v", err)
	}
	if err := repo.Delete(ctx, id); !errors.Is(err, boom) {
		t.Errorf("Delete: want boom, got %v", err)
	}
}
