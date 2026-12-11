CREATE TABLE jobs (
    id UUID PRIMARY KEY,

    operation_type VARCHAR(100) NOT NULL,
    execution_type VARCHAR(50) NOT NULL,

    payload JSONB NOT NULL,

    status VARCHAR(50) NOT NULL,

    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL,
    retry_delay VARCHAR(50) NOT NULL,

    scheduled_at TIMESTAMPTZ NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);
