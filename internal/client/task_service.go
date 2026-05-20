package client

import (
	"context"
	"fmt"
	"net/http"

	"kuske/internal/domain"
	"kuske/internal/port"
)

type TaskService struct {
	api *API
}

func (s *TaskService) Create(ctx context.Context, userID int64, req port.CreateTaskRequest) (*domain.Task, error) {
	var task domain.Task
	path := fmt.Sprintf("/internal/tasks/user/%d", userID)
	if err := s.api.do(ctx, http.MethodPost, path, req, &task, http.StatusCreated); err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) List(ctx context.Context, userID int64) ([]domain.Task, error) {
	var tasks []domain.Task
	path := fmt.Sprintf("/internal/tasks/user/%d", userID)
	if err := s.api.do(ctx, http.MethodGet, path, nil, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *TaskService) Update(ctx context.Context, userID int64, req port.UpdateTaskRequest) (*domain.Task, error) {
	var task domain.Task
	path := withUserID(fmt.Sprintf("/internal/tasks/%d", req.ID), userID)
	if err := s.api.do(ctx, http.MethodPut, path, req, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) Delete(ctx context.Context, id, userID int64) error {
	path := withUserID(fmt.Sprintf("/internal/tasks/%d", id), userID)
	return s.api.do(ctx, http.MethodDelete, path, nil, nil)
}
