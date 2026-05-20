package repo

import (
	"context"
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

func (r *TaskPostgres) Create(ctx context.Context, task *domain.Task) error {
	query := `
        INSERT INTO tasks (user_id, title, description, urgency, complexity, motivation, deadline, scheduled_date, status)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')
        RETURNING id, created_at`

	return r.db.QueryRowContext(ctx, query,
		task.UserID,
		task.Title,
		task.Description,
		task.Urgency,
		task.Complexity,
		task.Motivation,
		task.Deadline,
		task.ScheduledDate,
	).Scan(&task.ID, &task.CreatedAt)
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
            manually_placed = $9
        WHERE id = $10 AND user_id = $11`

	_, err := r.db.ExecContext(ctx, query,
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
	)
	if err != nil {
		return fmt.Errorf("TaskPostgres.Update: %w", err)
	}
	return nil
}

func (r *TaskPostgres) Delete(ctx context.Context, id, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("TaskPostgres.Delete: %w", err)
	}
	return nil
}

func (r *TaskPostgres) DeleteOldCompleted(ctx context.Context, daysAfterDone int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks WHERE status='done' AND updated_at < NOW() - ($1 || ' days')::INTERVAL`,
		daysAfterDone)
	return err
}
