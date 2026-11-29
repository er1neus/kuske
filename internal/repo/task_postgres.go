package repo

import (
	"context"
	"database/sql"
	"fmt"

	"kuske/internal/domain"

	"github.com/jmoiron/sqlx"
)

type TaskPostgres struct {
	db *sqlx.DB
}

func NewTaskPostgres(db *sqlx.DB) *TaskPostgres {
	return &TaskPostgres{db: db}
}

func (r *TaskPostgres) CreateWithSchedule(ctx context.Context, task *domain.Task, rescheduled []domain.Task) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("TaskPostgres.CreateWithSchedule begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	query := `
        INSERT INTO tasks (user_id, title, description, urgency, complexity, motivation, deadline, scheduled_date, status)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')
	        RETURNING id, created_at, updated_at`

	if err := tx.QueryRowContext(ctx, query,
		task.UserID,
		task.Title,
		task.Description,
		task.Urgency,
		task.Complexity,
		task.Motivation,
		task.Deadline,
		task.ScheduledDate,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt); err != nil {
		return fmt.Errorf("TaskPostgres.CreateWithSchedule insert: %w", err)
	}

	for i := range rescheduled {
		result, err := tx.ExecContext(ctx, `
			UPDATE tasks
			SET scheduled_date = $1, updated_at = NOW()
			WHERE id = $2 AND user_id = $3`,
			rescheduled[i].ScheduledDate,
			rescheduled[i].ID,
			task.UserID,
		)
		if err != nil {
			return fmt.Errorf("TaskPostgres.CreateWithSchedule update task %d: %w", rescheduled[i].ID, err)
		}
		if err := requireOneRow(result); err != nil {
			return fmt.Errorf("TaskPostgres.CreateWithSchedule update task %d: %w", rescheduled[i].ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("TaskPostgres.CreateWithSchedule commit: %w", err)
	}
	return nil
}

func (r *TaskPostgres) GetAllByUserID(ctx context.Context, userID int64) ([]domain.Task, error) {
	var tasks []domain.Task
	err := r.db.SelectContext(ctx, &tasks,
		`SELECT * FROM tasks WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskPostgres.GetAllByUserID: %w", err)
	}
	return tasks, nil
}

func (r *TaskPostgres) GetByID(ctx context.Context, id, userID int64) (*domain.Task, error) {
	var task domain.Task
	err := r.db.GetContext(ctx, &task,
		`SELECT * FROM tasks WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskPostgres.GetByID: %w", err)
	}
	return &task, nil
}

func (r *TaskPostgres) Update(ctx context.Context, task *domain.Task) error {
	query := `
        UPDATE tasks SET
            title = $1,
            description = $2,
            urgency = $3,
            complexity = $4,
            motivation = $5,
            deadline = $6,
            scheduled_date = $7,
            status = $8,
	            manually_placed = $9,
	            updated_at = NOW()
	        WHERE id = $10 AND user_id = $11
	        RETURNING updated_at`

	err := r.db.QueryRowContext(ctx, query,
		task.Title,
		task.Description,
		task.Urgency,
		task.Complexity,
		task.Motivation,
		task.Deadline,
		task.ScheduledDate,
		task.Status,
		task.ManuallyPlaced,
		task.ID,
		task.UserID,
	).Scan(&task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("TaskPostgres.Update: %w", err)
	}
	return nil
}

func (r *TaskPostgres) Delete(ctx context.Context, id, userID int64) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("TaskPostgres.Delete: %w", err)
	}
	if err := requireOneRow(result); err != nil {
		return fmt.Errorf("TaskPostgres.Delete: %w", err)
	}
	return nil
}

func requireOneRow(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *TaskPostgres) DeleteOldCompleted(ctx context.Context, daysAfterDone int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks WHERE status = 'done' AND updated_at < NOW() - make_interval(days => $1)`,
		daysAfterDone)
	if err != nil {
		return fmt.Errorf("TaskPostgres.DeleteOldCompleted: %w", err)
	}
	return nil
}
