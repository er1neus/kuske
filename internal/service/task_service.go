package service

import (
	"context"
	"fmt"
	"kuske/internal/domain"
	"kuske/internal/port"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type TaskService struct {
	repo port.TaskRepository
}

func NewTaskService(repo port.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, userID int64, req port.CreateTaskRequest) (*domain.Task, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if err := validateTaskFields(req.Title, req.Description, req.Urgency, req.Complexity, req.Motivation, ""); err != nil {
		return nil, err
	}
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user_id must be positive", port.ErrInvalidTask)
	}

	existing, err := s.repo.GetAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskService.Create: %w", err)
	}
	originalDates := make(map[int64]*time.Time, len(existing))
	for i := range existing {
		originalDates[existing[i].ID] = existing[i].ScheduledDate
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

	rescheduled := make([]domain.Task, 0, len(scheduled)-1)
	for _, t := range scheduled {
		if t.ID != 0 && !sameDate(t.ScheduledDate, originalDates[t.ID]) {
			rescheduled = append(rescheduled, t)
		}
	}
	if err := s.repo.CreateWithSchedule(ctx, taskToSave, rescheduled); err != nil {
		return nil, fmt.Errorf("TaskService.Create: %w", err)
	}

	return taskToSave, nil
}

func (s *TaskService) List(ctx context.Context, userID int64) ([]domain.Task, error) {
	tasks, err := s.repo.GetAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskService.List: %w", err)
	}
	return OrderTasksForDisplay(tasks), nil
}

func (s *TaskService) Update(ctx context.Context, userID int64, req port.UpdateTaskRequest) (*domain.Task, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if err := validateTaskFields(req.Title, req.Description, req.Urgency, req.Complexity, req.Motivation, req.Status); err != nil {
		return nil, err
	}
	if userID <= 0 || req.ID <= 0 {
		return nil, fmt.Errorf("%w: task and user ids must be positive", port.ErrInvalidTask)
	}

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

func (s *TaskService) Patch(ctx context.Context, userID, taskID int64, req port.PatchTaskRequest) (*domain.Task, error) {
	if userID <= 0 || taskID <= 0 {
		return nil, fmt.Errorf("%w: task and user ids must be positive", port.ErrInvalidTask)
	}
	if req.Empty() {
		return nil, fmt.Errorf("%w: patch must contain at least one field", port.ErrInvalidTask)
	}

	task, err := s.repo.GetByID(ctx, taskID, userID)
	if err != nil {
		return nil, fmt.Errorf("TaskService.Patch: task not found")
	}

	if req.Title != nil {
		task.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		task.Description = strings.TrimSpace(*req.Description)
	}
	if req.Urgency != nil {
		task.Urgency = *req.Urgency
	}
	if req.Complexity != nil {
		task.Complexity = *req.Complexity
	}
	if req.Motivation != nil {
		task.Motivation = *req.Motivation
	}
	if req.Deadline.Set {
		task.Deadline = req.Deadline.Value
	}
	if req.ScheduledDate.Set {
		task.ScheduledDate = req.ScheduledDate.Value
	}
	if req.Status != nil {
		task.Status = domain.TaskStatus(*req.Status)
	}
	if req.ManuallyPlaced != nil {
		task.ManuallyPlaced = *req.ManuallyPlaced
	}

	if err := validateTaskFields(
		task.Title,
		task.Description,
		task.Urgency,
		task.Complexity,
		task.Motivation,
		string(task.Status),
	); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("TaskService.Patch: %w", err)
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
	if err := s.repo.DeleteOldCompleted(ctx, 14); err != nil {
		log.Error().Err(err).Msg("Old task cleanup failed")
	}
}

func validateTaskFields(title, description string, urgency, complexity, motivation int, status string) error {
	if len([]rune(title)) < 3 || len([]rune(title)) > 120 {
		return fmt.Errorf("%w: title must contain 3 to 120 characters", port.ErrInvalidTask)
	}
	if len([]rune(description)) > 2000 {
		return fmt.Errorf("%w: description must not exceed 2000 characters", port.ErrInvalidTask)
	}
	if urgency < 1 || urgency > 5 {
		return fmt.Errorf("%w: urgency must be between 1 and 5", port.ErrInvalidTask)
	}
	if complexity < 1 || complexity > 5 {
		return fmt.Errorf("%w: complexity must be between 1 and 5", port.ErrInvalidTask)
	}
	if motivation < 1 || motivation > 5 {
		return fmt.Errorf("%w: motivation must be between 1 and 5", port.ErrInvalidTask)
	}
	if status != "" && status != string(domain.StatusPending) && status != string(domain.StatusDone) {
		return fmt.Errorf("%w: unsupported status", port.ErrInvalidTask)
	}
	return nil
}

func sameDate(left, right *time.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equal(*right)
}
