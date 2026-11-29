DROP INDEX IF EXISTS idx_users_telegram_link_token;
DROP INDEX IF EXISTS idx_tasks_user_created_at;

CREATE INDEX IF NOT EXISTS idx_tasks_user_id
    ON tasks (user_id);

ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS tasks_status_check,
    ALTER COLUMN description DROP NOT NULL,
    ALTER COLUMN description DROP DEFAULT,
    ALTER COLUMN user_id DROP NOT NULL;
