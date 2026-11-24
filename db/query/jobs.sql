-- name: CreateJob :one
INSERT INTO jobs (
    id,
    name,
    payload,
    scheduled_at,
    created_at
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;


-- name: GetJobByID :one
SELECT *
FROM jobs
WHERE id = $1;


-- name: GetAllJobs :many
SELECT *
FROM jobs
ORDER BY created_at DESC;


-- name: DeleteJob :execrows
DELETE FROM jobs
WHERE id = $1;


-- name: ClaimingPendingJobs :many
WITH jobs_to_claim AS (
    SELECT id
    FROM jobs
    WHERE status = 'pending'
        AND run_at <= NOW()
        AND attempt_count < max_attempts
    ORDER BY run_at ASC, created_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
UPDATE jobs 
SET 
    status = 'running',
    started_at = NOW(),
    updated_at = NOW(),
    attempt_count = attempt_count + 1
FROM jobs_to_claim
WHERE jobs.id = jobs_to_claim.id
RETURNING jobs.*;


-- name: MarkJobCompleted :exec
UPDATE jobs
SET
    status = 'completed',
    completed_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND status = 'running';

-- name: MarkJobForRetry :exec
UPDATE jobs
SET
    status = 'pending',
    run_at = $2,
    last_error = $3,
    started_at = NULL,
    updated_at = NOW()
WHERE id = $1
AND status = 'running';


-- name: MarkJobFailed :exec
UPDATE jobs
SET
    status = 'failed',
    last_error = $2,
    updated_at = NOW()
WHERE id = $1
    AND status = 'running';