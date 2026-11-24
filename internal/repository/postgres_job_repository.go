package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	db "github.com/Anand-Jangid/go-scheduler/db/sqlc"
	"github.com/Anand-Jangid/go-scheduler/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// PostgresJobRepository implements JobRepository on top of the sqlc-generated
// queries. All SQL lives in db/query/*.sql; this type only maps between
// application models (model.Job) and database models (db.Job).
type PostgresJobRepository struct {
	queries db.Querier
}

// MarkJobCompleted implements [JobRepository].
func (r *PostgresJobRepository) MarkJobCompleted(ctx context.Context, id uuid.UUID) error {
	return r.queries.MarkJobCompleted(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

// MarkJobFailed implements [JobRepository].
func (r *PostgresJobRepository) MarkJobFailed(ctx context.Context, id uuid.UUID, executionError string) error {
	return r.queries.MarkJobFailed(ctx, db.MarkJobFailedParams{
		ID: pgtype.UUID{Bytes: id, Valid: true},
		LastError: pgtype.Text{
			String: executionError,
			Valid: true,
		},
	})
}

// MarkJobForRetry implements [JobRepository].
func (r *PostgresJobRepository) MarkJobForRetry(ctx context.Context, id uuid.UUID, nextRunAt time.Time, executionError string) error {
	return r.queries.MarkJobForRetry(ctx, db.MarkJobForRetryParams{
		ID: pgtype.UUID{
			Bytes: id,
			Valid: true,
		},
		RunAt: pgtype.Timestamptz{
			Time: nextRunAt,
			Valid: true,
		},
		LastError: pgtype.Text{
			String: executionError,
			Valid: true,
		},
	})
}

func NewPostgresJobRepository(queries db.Querier) *PostgresJobRepository {
	return &PostgresJobRepository{queries: queries}
}

func toModel(j db.Job) model.Job {
	return model.Job{
		Id:          uuid.UUID(j.ID.Bytes),
		Name:        j.Name,
		Payload:     j.Payload,
		ScheduledAt: j.ScheduledAt.Time,
		CreatedAt:   j.CreatedAt.Time,
	}
}

func (r *PostgresJobRepository) Create(ctx context.Context, job model.Job) error {
	_, err := r.queries.CreateJob(ctx, db.CreateJobParams{
		ID:          pgtype.UUID{Bytes: job.Id, Valid: true},
		Name:        job.Name,
		Payload:     job.Payload,
		ScheduledAt: pgtype.Timestamptz{Time: job.ScheduledAt, Valid: true},
		CreatedAt:   pgtype.Timestamptz{Time: job.CreatedAt, Valid: true},
	})
	return err
}

func (r *PostgresJobRepository) GetById(ctx context.Context, id uuid.UUID) (model.Job, error) {
	dbJob, err := r.queries.GetJobByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Job{}, ErrorNotFound
	}
	if err != nil {
		return model.Job{}, err
	}
	return toModel(dbJob), nil
}

func (r *PostgresJobRepository) GetAll(ctx context.Context) ([]model.Job, error) {
	dbJobs, err := r.queries.GetAllJobs(ctx)
	if err != nil {
		return nil, err
	}

	jobs := make([]model.Job, 0, len(dbJobs))
	for _, dbJob := range dbJobs {
		jobs = append(jobs, toModel(dbJob))
	}
	return jobs, nil
}

func (r *PostgresJobRepository) Delete(ctx context.Context, id uuid.UUID) error {
	rowsAffected, err := r.queries.DeleteJob(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrorNotFound
	}
	return nil
}

func (r *PostgresJobRepository) ClaimPendingJobs(ctx context.Context, limit int32) ([]model.Job, error) {
	jobs, err := r.queries.ClaimingPendingJobs(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("Claiming pending jobs: %w", err)
	}

	modelJobs := make([]model.Job, 0, len(jobs))
	for _, job := range jobs {
		modelJobs = append(modelJobs, toModel(job))
	}
	return modelJobs, nil
}

var _ JobRepository = (*PostgresJobRepository)(nil)
