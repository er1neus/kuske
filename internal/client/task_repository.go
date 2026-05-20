package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"kuske/internal/domain"
	"kuske/internal/port"
)

type TaskRepository struct {
	api *API
}

func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	var created domain.Task
	path := fmt.Sprintf("/internal/tasks/user/%d", task.UserID)
	req := port.CreateTaskRequest{
		Title:       task.Title,
		Description: task.Description,
		Urgency:     task.Urgency,
		Complexity:  task.Complexity,
		Motivation:  task.Motivation,
		Deadline:    task.Deadline,
	}
	if err := r.api.do(ctx, http.MethodPost, path, req, &created, http.StatusCreated); err != nil {
		return err
	}
	*task = created
	return nil
}

func (r *TaskRepository) GetAllByUserID(ctx context.Context, userID int64) ([]domain.Task, error) {
	var tasks []domain.Task
	path := fmt.Sprintf("/internal/tasks/user/%d", userID)
	if err := r.api.do(ctx, http.MethodGet, path, nil, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id, userID int64) (*domain.Task, error) {
	var task domain.Task
	path := withUserID(fmt.Sprintf("/internal/tasks/%d", id), userID)
	if err := r.api.do(ctx, http.MethodGet, path, nil, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
	path := withUserID(fmt.Sprintf("/internal/tasks/%d", task.ID), task.UserID)
	req := port.UpdateTaskRequest{
		ID:             task.ID,
		Title:          task.Title,
		Description:    task.Description,
		Urgency:        task.Urgency,
		Complexity:     task.Complexity,
		Motivation:     task.Motivation,
		Deadline:       task.Deadline,
		ScheduledDate:  task.ScheduledDate,
		Status:         string(task.Status),
		ManuallyPlaced: task.ManuallyPlaced,
	}

	var updated domain.Task
	if err := r.api.do(ctx, http.MethodPut, path, req, &updated); err != nil {
		return err
	}
	*task = updated
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id, userID int64) error {
	path := withUserID(fmt.Sprintf("/internal/tasks/%d", id), userID)
	return r.api.do(ctx, http.MethodDelete, path, nil, nil)
}

func (r *TaskRepository) DeleteOldCompleted(ctx context.Context, daysAfterDone int) error {
	return errUnsupported
}

func withUserID(path string, userID int64) string {
	values := url.Values{}
	values.Set("user_id", strconv.FormatInt(userID, 10))
	return path + "?" + values.Encode()
}
