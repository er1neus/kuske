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
