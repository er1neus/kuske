CREATE TABLE tasks (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT REFERENCES users(id) ON DELETE CASCADE,
    title           VARCHAR(120) NOT NULL,
    description     TEXT,
    urgency         SMALLINT NOT NULL CHECK (urgency BETWEEN 1 AND 5),
    complexity      SMALLINT NOT NULL CHECK (complexity BETWEEN 1 AND 5),
    motivation      SMALLINT NOT NULL CHECK (motivation BETWEEN 1 AND 5),
    deadline        DATE,
    scheduled_date  DATE,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    manually_placed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_user_id   ON tasks(user_id);
CREATE INDEX idx_tasks_scheduled ON tasks(user_id, scheduled_date);