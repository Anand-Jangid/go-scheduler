package sqlc_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "github.com/Anand-Jangid/go-scheduler/db/sqlc"
)

// newTestQueries connects to TEST_DB_URL, creates a throwaway schema, applies
// all *.up.sql migrations inside it, and drops it when the test ends. Your real
// tables are never touched. The test is skipped when TEST_DB_URL is not set.
func newTestQueries(t *testing.T) (*db.Queries, *pgxpool.Pool) {
	t.Helper()

	url := os.Getenv("TEST_DB_URL")
	if url == "" {
		t.Skip("TEST_DB_URL not set; skipping database test")
	}
	ctx := context.Background()
	schema := "test_" + uuid.NewString()[:8]

	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect with schema: %v", err)
	}
	t.Cleanup(pool.Close)

	files, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	sort.Strings(files)
	for _, f := range files {
		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
	return db.New(pool), pool
}

// insertJob inserts a job with explicit lifecycle fields. CreateJob does not
// set run_at/status/attempt_count, so the test inserts directly.
func insertJob(t *testing.T, pool *pgxpool.Pool, name, status string, runAt time.Time, attempts int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO jobs (id, name, scheduled_at, run_at, status, attempt_count)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		id, name, runAt, runAt, status, attempts)
	if err != nil {
		t.Fatalf("insert %s: %v", name, err)
	}
	return id
}

func TestClaimingPendingJobs_ClaimsEligibleJobs(t *testing.T) {
	queries, pool := newTestQueries(t)
	ctx := context.Background()
	past := time.Now().Add(-time.Minute)

	// Three eligible jobs, with different starting attempt counts.
	eligible := map[uuid.UUID]int16{
		insertJob(t, pool, "eligible-0", "pending", past, 0): 0,
		insertJob(t, pool, "eligible-1", "pending", past, 1): 1,
		insertJob(t, pool, "eligible-2", "pending", past, 2): 2,
	}
	// Jobs that must NOT be claimed.
	future := insertJob(t, pool, "future", "pending", time.Now().Add(time.Hour), 0)
	running := insertJob(t, pool, "already-running", "running", past, 0)
	exhausted := insertJob(t, pool, "exhausted", "pending", past, 5) // max_attempts defaults to 5

	claimed, err := queries.ClaimingPendingJobs(ctx, 10)
	if err != nil {
		t.Fatalf("ClaimingPendingJobs: %v", err)
	}

	if len(claimed) != len(eligible) {
		t.Fatalf("claimed %d jobs, want %d", len(claimed), len(eligible))
	}
	for _, j := range claimed {
		id := uuid.UUID(j.ID.Bytes)
		before, ok := eligible[id]
		if !ok {
			t.Fatalf("claimed ineligible job %s (%s)", j.Name, id)
		}
		if j.Status != "running" {
			t.Errorf("%s: status = %q, want running", j.Name, j.Status)
		}
		if j.AttemptCount != before+1 {
			t.Errorf("%s: attempt_count = %d, want %d", j.Name, j.AttemptCount, before+1)
		}
		if !j.StartedAt.Valid {
			t.Errorf("%s: started_at not set", j.Name)
		}
	}

	// The returned rows must match what was persisted.
	for id, before := range eligible {
		got, err := queries.GetJobByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
		if err != nil {
			t.Fatalf("GetJobByID: %v", err)
		}
		if got.Status != "running" || got.AttemptCount != before+1 {
			t.Errorf("%s persisted as status=%q attempts=%d", got.Name, got.Status, got.AttemptCount)
		}
	}

	// Ineligible jobs are untouched.
	for name, id := range map[string]uuid.UUID{"future": future, "already-running": running, "exhausted": exhausted} {
		got, err := queries.GetJobByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
		if err != nil {
			t.Fatalf("GetJobByID: %v", err)
		}
		wantAttempts := map[string]int16{"future": 0, "already-running": 0, "exhausted": 5}[name]
		wantStatus := map[string]string{"future": "pending", "already-running": "running", "exhausted": "pending"}[name]
		if got.Status != wantStatus || got.AttemptCount != wantAttempts {
			t.Errorf("%s changed: status=%q attempts=%d", name, got.Status, got.AttemptCount)
		}
	}

	// Nothing is left to claim, so a second call returns no rows.
	again, err := queries.ClaimingPendingJobs(ctx, 10)
	if err != nil {
		t.Fatalf("second ClaimingPendingJobs: %v", err)
	}
	if len(again) != 0 {
		t.Errorf("second claim returned %d jobs, want 0", len(again))
	}
}

func TestClaimingPendingJobs_RespectsLimit(t *testing.T) {
	queries, pool := newTestQueries(t)
	ctx := context.Background()
	past := time.Now().Add(-time.Minute)

	for i := 0; i < 5; i++ {
		insertJob(t, pool, fmt.Sprintf("job-%d", i), "pending", past, 0)
	}

	claimed, err := queries.ClaimingPendingJobs(ctx, 2)
	if err != nil {
		t.Fatalf("ClaimingPendingJobs: %v", err)
	}
	if len(claimed) != 2 {
		t.Fatalf("claimed %d jobs, want 2", len(claimed))
	}

	rest, err := queries.ClaimingPendingJobs(ctx, 10)
	if err != nil {
		t.Fatalf("ClaimingPendingJobs: %v", err)
	}
	if len(rest) != 3 {
		t.Errorf("remaining claim returned %d jobs, want 3", len(rest))
	}
}
