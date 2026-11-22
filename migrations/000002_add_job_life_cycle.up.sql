ALTER TABLE jobs 
ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending', 'running', 'completed', 'failed')),
ADD COLUMN attempt_count SMALLINT NOT NULL DEFAULT 0
    CONSTRAINT jobs_attempt_count_non_negative CHECK (attempt_count >= 0),
ADD COLUMN max_attempts SMALLINT NOT NULL DEFAULT 5
    CONSTRAINT jobs_max_attempts_positive CHECK (max_attempts > 0),
ADD COLUMN run_at TIMESTAMPTZ,
ADD COLUMN last_error TEXT,
ADD COLUMN started_at TIMESTAMPTZ,
ADD COLUMN completed_at TIMESTAMPTZ,
ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();