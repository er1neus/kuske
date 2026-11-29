package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"kuske/internal/domain"
	"kuske/internal/port"
)

func TestTaskServiceCreateValidatesInput(t *testing.T) {
	tests := []struct {
		name string
		req  port.CreateTaskRequest
	}{
		{name: "blank title", req: validCreateRequest("   ")},
		{name: "urgency below range", req: withUrgency(validCreateRequest("Valid task"), 0)},
		{name: "complexity above range", req: withComplexity(validCreateRequest("Valid task"), 6)},
		{name: "motivation above range", req: withMotivation(validCreateRequest("Valid task"), 6)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeTaskRepository{}
			service := NewTaskService(repo)

			_, err := service.Create(context.Background(), 1, tt.req)
			if !errors.Is(err, port.ErrInvalidTask) {
				t.Fatalf("error = %v, want ErrInvalidTask", err)
			}
			if repo.listCalls != 0 || repo.createWithScheduleCalls != 0 {
				t.Fatal("repository was called for invalid input")
			}
		})
	}
}

func TestTaskServiceCreateUsesAtomicRepositoryOperation(t *testing.T) {
	repo := &fakeTaskRepository{
		tasks: []domain.Task{{
			ID:         7,
			UserID:     1,
			Title:      "Existing task",
			Urgency:    2,
			Complexity: 2,
			Motivation: 3,
			Status:     domain.StatusPending,
		}},
	}
	service := NewTaskService(repo)

	created, err := service.Create(context.Background(), 1, validCreateRequest("  New task  "))
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if repo.createWithScheduleCalls != 1 {
		t.Fatalf("CreateWithSchedule calls = %d, want 1", repo.createWithScheduleCalls)
	}
	if repo.updateCalls != 0 {
		t.Fatal("non-atomic repository methods were called")
	}
	if len(repo.rescheduled) != 1 || repo.rescheduled[0].ID != 7 {
		t.Fatalf("rescheduled tasks = %#v, want existing task 7", repo.rescheduled)
	}
	if created.ID != 99 {
		t.Fatalf("created task id = %d, want 99", created.ID)
	}
	if created.Title != "New task" {
		t.Fatalf("created task title = %q, want trimmed title", created.Title)
	}
}

func TestTaskServiceCreateDoesNotRewriteUnchangedSchedule(t *testing.T) {
	scheduledDate := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)
	repo := &fakeTaskRepository{
		tasks: []domain.Task{{
			ID:             7,
			UserID:         1,
			Title:          "Manually scheduled task",
			Urgency:        2,
			Complexity:     2,
			Motivation:     3,
			ScheduledDate:  &scheduledDate,
			ManuallyPlaced: true,
			Status:         domain.StatusPending,
		}},
	}
	service := NewTaskService(repo)

	if _, err := service.Create(context.Background(), 1, validCreateRequest("New task")); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if len(repo.rescheduled) != 0 {
		t.Fatalf("unchanged task was sent for update: %#v", repo.rescheduled)
	}
}

func TestTaskServiceUpdateRejectsUnsupportedStatus(t *testing.T) {
	repo := &fakeTaskRepository{}
	service := NewTaskService(repo)
	req := port.UpdateTaskRequest{
		ID:         1,
		Title:      "Valid task",
		Urgency:    3,
		Complexity: 3,
		Motivation: 3,
		Status:     "archived",
	}

	_, err := service.Update(context.Background(), 1, req)
	if !errors.Is(err, port.ErrInvalidTask) {
		t.Fatalf("error = %v, want ErrInvalidTask", err)
	}
	if repo.getByIDCalls != 0 {
		t.Fatal("repository was called for invalid status")
	}
}

func TestTaskServicePatchPreservesOmittedFields(t *testing.T) {
	deadline := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	scheduledDate := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	repo := &fakeTaskRepository{task: &domain.Task{
		ID:             7,
		UserID:         1,
		Title:          "Existing task",
		Description:    "Keep this description",
		Urgency:        4,
		Complexity:     2,
		Motivation:     3,
		Deadline:       &deadline,
		ScheduledDate:  &scheduledDate,
		Status:         domain.StatusPending,
		ManuallyPlaced: true,
	}}
	service := NewTaskService(repo)
	status := string(domain.StatusDone)

	updated, err := service.Patch(context.Background(), 1, 7, port.PatchTaskRequest{Status: &status})
	if err != nil {
		t.Fatalf("Patch() error: %v", err)
	}
	if updated.Status != domain.StatusDone {
		t.Fatalf("status = %q, want done", updated.Status)
	}
	if updated.Deadline == nil || !updated.Deadline.Equal(deadline) {
		t.Fatalf("deadline was changed: %v", updated.Deadline)
	}
	if updated.ScheduledDate == nil || !updated.ScheduledDate.Equal(scheduledDate) {
		t.Fatalf("scheduled date was changed: %v", updated.ScheduledDate)
	}
	if !updated.ManuallyPlaced || updated.Description != "Keep this description" {
		t.Fatalf("omitted fields were changed: %#v", updated)
	}
	if repo.updateCalls != 1 {
		t.Fatalf("Update calls = %d, want 1", repo.updateCalls)
	}
}

func TestTaskServicePatchCanClearDeadline(t *testing.T) {
	deadline := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	repo := &fakeTaskRepository{task: &domain.Task{
		ID:         7,
		UserID:     1,
		Title:      "Existing task",
		Urgency:    4,
		Complexity: 2,
		Motivation: 3,
		Deadline:   &deadline,
		Status:     domain.StatusPending,
	}}
	service := NewTaskService(repo)

	updated, err := service.Patch(context.Background(), 1, 7, port.PatchTaskRequest{
		Deadline: port.OptionalTime{Set: true},
	})
	if err != nil {
		t.Fatalf("Patch() error: %v", err)
	}
	if updated.Deadline != nil {
		t.Fatalf("deadline = %v, want nil", updated.Deadline)
	}
}

func TestTaskServicePatchRejectsEmptyAndInvalidRequests(t *testing.T) {
	repo := &fakeTaskRepository{task: &domain.Task{
		ID: 7, UserID: 1, Title: "Existing task",
		Urgency: 3, Complexity: 3, Motivation: 3, Status: domain.StatusPending,
	}}
	service := NewTaskService(repo)

	if _, err := service.Patch(context.Background(), 1, 7, port.PatchTaskRequest{}); !errors.Is(err, port.ErrInvalidTask) {
		t.Fatalf("empty patch error = %v, want ErrInvalidTask", err)
	}
	invalidUrgency := 6
	if _, err := service.Patch(context.Background(), 1, 7, port.PatchTaskRequest{Urgency: &invalidUrgency}); !errors.Is(err, port.ErrInvalidTask) {
		t.Fatalf("invalid patch error = %v, want ErrInvalidTask", err)
	}
	if repo.updateCalls != 0 {
		t.Fatalf("Update calls = %d, want 0", repo.updateCalls)
	}
}

func validCreateRequest(title string) port.CreateTaskRequest {
	return port.CreateTaskRequest{Title: title, Urgency: 3, Complexity: 3, Motivation: 3}
}

func withUrgency(req port.CreateTaskRequest, value int) port.CreateTaskRequest {
	req.Urgency = value
	return req
}

func withComplexity(req port.CreateTaskRequest, value int) port.CreateTaskRequest {
	req.Complexity = value
	return req
}

func withMotivation(req port.CreateTaskRequest, value int) port.CreateTaskRequest {
	req.Motivation = value
	return req
}

type fakeTaskRepository struct {
	tasks                   []domain.Task
	task                    *domain.Task
	rescheduled             []domain.Task
	listCalls               int
	getByIDCalls            int
	createWithScheduleCalls int
	updateCalls             int
}

func (r *fakeTaskRepository) CreateWithSchedule(_ context.Context, task *domain.Task, rescheduled []domain.Task) error {
	r.createWithScheduleCalls++
	r.rescheduled = append([]domain.Task(nil), rescheduled...)
	task.ID = 99
	task.CreatedAt = time.Now()
	task.UpdatedAt = task.CreatedAt
	return nil
}

func (r *fakeTaskRepository) GetAllByUserID(_ context.Context, _ int64) ([]domain.Task, error) {
	r.listCalls++
	return append([]domain.Task(nil), r.tasks...), nil
}

func (r *fakeTaskRepository) GetByID(_ context.Context, _, _ int64) (*domain.Task, error) {
	r.getByIDCalls++
	if r.task != nil {
		copy := *r.task
		return &copy, nil
	}
	return nil, errors.New("not found")
}

func (r *fakeTaskRepository) Update(_ context.Context, task *domain.Task) error {
	r.updateCalls++
	copy := *task
	r.task = &copy
	return nil
}

func (r *fakeTaskRepository) Delete(_ context.Context, _, _ int64) error {
	return nil
}

func (r *fakeTaskRepository) DeleteOldCompleted(_ context.Context, _ int) error {
	return nil
}
