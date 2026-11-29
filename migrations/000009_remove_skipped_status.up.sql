UPDATE tasks
SET status = 'pending', updated_at = NOW()
WHERE status = 'skipped';

ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS tasks_status_check;

ALTER TABLE tasks
    ADD CONSTRAINT tasks_status_check
    CHECK (status IN ('pending', 'done'));
