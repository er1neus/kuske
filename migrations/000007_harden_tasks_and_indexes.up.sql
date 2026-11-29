ALTER TABLE tasks
    ALTER COLUMN user_id SET NOT NULL;

UPDATE tasks
SET description = ''
WHERE description IS NULL;

ALTER TABLE tasks
    ALTER COLUMN description SET DEFAULT '',
    ALTER COLUMN description SET NOT NULL;

ALTER TABLE tasks
    ADD CONSTRAINT tasks_status_check
    CHECK (status IN ('pending', 'done', 'skipped'));

DROP INDEX IF EXISTS idx_tasks_user_id;

CREATE INDEX idx_tasks_user_created_at
    ON tasks (user_id, created_at DESC);

CREATE UNIQUE INDEX idx_users_telegram_link_token
    ON users (telegram_link_token)
    WHERE telegram_link_token IS NOT NULL;
