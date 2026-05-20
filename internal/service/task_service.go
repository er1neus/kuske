package service

import (
	"context"
	"fmt"
	"kuske/internal/domain"
	"kuske/internal/port"
	"time"
)

type TaskService struct {
	repo port.TaskRepository
}

func NewTaskService(repo port.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, userID int64, req port.CreateTaskRequest) (*domain.Task, error) {
	existing, err := s.repo.GetAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskService.Create: %w", err)
	}

	newTask := domain.Task{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Urgency:     req.Urgency,
		Complexity:  req.Complexity,
		Motivation:  req.Motivation,
		Deadline:    req.Deadline,
		Status:      domain.StatusPending,
	}

	all := append(existing, newTask)
	scheduled := SchedulerService(all, time.Now())

	var taskToSave *domain.Task
	for i := range scheduled {
		if scheduled[i].ID == 0 {
			taskToSave = &scheduled[i]
			break
		}
	}
	if taskToSave == nil {
		taskToSave = &newTask
	}

	if err := s.repo.Create(ctx, taskToSave); err != nil {
		return nil, fmt.Errorf("TaskService.Create: %w", err)
	}

	for _, t := range scheduled {
		if t.ID != 0 {
			_ = s.repo.Update(ctx, &t)
		}
	}

	return taskToSave, nil
}

func (s *TaskService) List(ctx context.Context, userID int64) ([]domain.Task, error) {
	tasks, err := s.repo.GetAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskService.List: %w", err)
	}
	return tasks, nil
}

func (s *TaskService) Update(ctx context.Context, userID int64, req port.UpdateTaskRequest) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, req.ID, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskService.Update: task not found")
	}

	task.Title = req.Title
	task.Description = req.Description
	task.Urgency = req.Urgency
	task.Complexity = req.Complexity
	task.Motivation = req.Motivation
	task.Deadline = req.Deadline
	task.ScheduledDate = req.ScheduledDate
	task.ManuallyPlaced = req.ManuallyPlaced
	if req.Status != "" {
		task.Status = domain.TaskStatus(req.Status)
	}

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("TaskService.Update: %w", err)
	}
	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, id, userID int64) error {
	if err := s.repo.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("TaskService.Delete: %w", err)
	}
	return nil
}

func (s *TaskService) StartAutoCleanup(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.cleanupOldTasks(ctx)
		}
	}
}

func (s *TaskService) cleanupOldTasks(ctx context.Context) {
	_ = s.repo.DeleteOldCompleted(ctx, 14)
}
