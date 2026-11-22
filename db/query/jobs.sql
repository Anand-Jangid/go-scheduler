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