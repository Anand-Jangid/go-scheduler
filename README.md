# go-scheduler

## Running

```bash
# Apply the schema once
psql "$DB_URL" -f migrations/000001_create_jobs_table.up.sql

# Start the server (listens on :8080)
DB_URL="postgres://user:password@localhost:5432/dbname?sslmode=disable" go run .
```

## API

Base URL: `http://localhost:8080`

> **Tip:** the examples below use `curl -i` to show the status line and headers.
> Don't pipe `-i` output into `jq`, because the headers aren't JSON and jq fails with
> `parse error: Invalid numeric literal`. To pretty-print, use `curl -s ... | jq`,
> or `curl -sv ... | jq` if you also want the headers (they go to stderr).

| Method | Path         | Description      |
|--------|--------------|------------------|
| GET    | `/health`    | Health check     |
| POST   | `/jobs`      | Create a job     |
| GET    | `/jobs`      | List all jobs    |
| GET    | `/jobs/{id}` | Get a job by id  |
| DELETE | `/jobs/{id}` | Delete a job     |

### Health check

```bash
curl -i http://localhost:8080/health
```

Response `200 OK`:

```
Scheduler service is healthy
```

### Create a job

`scheduled_at` must be an RFC 3339 timestamp in the future, and `name` is required.

```bash
curl -i -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "send-report",
    "payload": "hello",
    "scheduled_at": "2030-01-01T10:00:00Z"
  }'
```

Response `201 Created`:

```json
{
  "id": "01a203d0-8e90-7520-ad97-091b974c53a8",
  "name": "send-report",
  "payload": "hello",
  "scheduled_at": "2030-01-01T10:00:00Z",
  "created_at": "2026-11-22T20:42:09.360336+05:30"
}
```

Errors (`400 Bad Request`):

```json
{"error": "Invalid request payload"}
{"error": "job name is required"}
{"error": "Schedule time cannot be in past"}
```

### List all jobs

Jobs are returned newest first (by `created_at`).

```bash
curl -i http://localhost:8080/jobs
```

Response `200 OK`:

```json
[
  {
    "id": "01a203d0-8e90-7520-ad97-091b974c53a8",
    "name": "send-report",
    "payload": "hello",
    "scheduled_at": "2030-01-01T15:30:00+05:30",
    "created_at": "2026-11-22T20:42:09.360336+05:30"
  }
]
```

### Get a job by id

```bash
curl -i http://localhost:8080/jobs/01a203d0-8e90-7520-ad97-091b974c53a8
```

Response `200 OK`: a single job object (same shape as above).

Errors:

| Status | Body                            |
|--------|---------------------------------|
| 400    | `{"error":"Invalid job id"}`    |
| 404    | `{"error":"job not found"}`     |

### Delete a job

```bash
curl -i -X DELETE http://localhost:8080/jobs/01a203d0-8e90-7520-ad97-091b974c53a8
```

Response `204 No Content` (empty body).

Errors:

| Status | Body                            |
|--------|---------------------------------|
| 400    | `{"error":"Invalid job id"}`    |
| 404    | `{"error":"job not found"}`     |

### End-to-end example

Create a job, capture its id, then fetch and delete it (requires [`jq`](https://jqlang.github.io/jq/)):

```bash
ID=$(curl -s -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"name":"demo","payload":"hello","scheduled_at":"2030-01-01T10:00:00Z"}' | jq -r .id)

curl -s http://localhost:8080/jobs/$ID | jq
curl -s http://localhost:8080/jobs | jq
curl -i -X DELETE http://localhost:8080/jobs/$ID
```
