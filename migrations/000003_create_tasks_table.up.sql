CREATE TABLE tasks (
    id UUID PRIMARY KEY,
    workflow_id UUID NOT NULL REFERENCES workflows(id),
    name VARCHAR(50) NOT NULL,
    description VARCHAR(120) NOT NULL,
    job_type VARCHAR(20) NOT NULL,
    payload JSONB,
    dependencies UUID[] NOT NULL DEFAULT '{}',
    configuration JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
