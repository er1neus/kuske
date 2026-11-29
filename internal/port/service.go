package port

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"kuske/internal/domain"
)

var (
	ErrInvalidTask                = errors.New("invalid task")
	ErrNotFound                   = errors.New("not found")
	ErrTelegramChatIDAlreadyInUse = errors.New("telegram chat id already in use")
)

type UserService interface {
	Register(ctx context.Context, username, email, phone, password string) (*domain.User, error)
	Login(ctx context.Context, username, password string) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GenerateTelegramLink(ctx context.Context, userID int64, botUsername string) (string, error)
	ClearTelegramChatID(ctx context.Context, userID int64) error
}

type AppSettingsService interface {
	IsRegistrationEnabled(ctx context.Context) (bool, error)
	ToggleRegistrationEnabled(ctx context.Context) (bool, error)
}

type TaskService interface {
	Create(ctx context.Context, userID int64, req CreateTaskRequest) (*domain.Task, error)
	List(ctx context.Context, userID int64) ([]domain.Task, error)
	Update(ctx context.Context, userID int64, req UpdateTaskRequest) (*domain.Task, error)
	Patch(ctx context.Context, userID, taskID int64, req PatchTaskRequest) (*domain.Task, error)
	Delete(ctx context.Context, id, userID int64) error
}

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=3,max=120"`
	Description string     `json:"description" binding:"max=2000"`
	Urgency     int        `json:"urgency" binding:"required,min=1,max=5"`
	Complexity  int        `json:"complexity" binding:"required,min=1,max=5"`
	Motivation  int        `json:"motivation" binding:"required,min=1,max=5"`
	Deadline    *time.Time `json:"deadline"`
}

type UpdateTaskRequest struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title" binding:"required,min=3,max=120"`
	Description    string     `json:"description" binding:"max=2000"`
	Urgency        int        `json:"urgency" binding:"required,min=1,max=5"`
	Complexity     int        `json:"complexity" binding:"required,min=1,max=5"`
	Motivation     int        `json:"motivation" binding:"required,min=1,max=5"`
	Deadline       *time.Time `json:"deadline"`
	ScheduledDate  *time.Time `json:"scheduled_date"`
	Status         string     `json:"status" binding:"omitempty,oneof=pending done"`
	ManuallyPlaced bool       `json:"manually_placed"`
}

type PatchTaskRequest struct {
	Title          *string      `json:"title"`
	Description    *string      `json:"description"`
	Urgency        *int         `json:"urgency"`
	Complexity     *int         `json:"complexity"`
	Motivation     *int         `json:"motivation"`
	Deadline       OptionalTime `json:"deadline"`
	ScheduledDate  OptionalTime `json:"scheduled_date"`
	Status         *string      `json:"status"`
	ManuallyPlaced *bool        `json:"manually_placed"`
}

func (r PatchTaskRequest) Empty() bool {
	return r.Title == nil &&
		r.Description == nil &&
		r.Urgency == nil &&
		r.Complexity == nil &&
		r.Motivation == nil &&
		!r.Deadline.Set &&
		!r.ScheduledDate.Set &&
		r.Status == nil &&
		r.ManuallyPlaced == nil
}

// OptionalTime distinguishes an omitted JSON field from an explicit null.
// This is required for PATCH: omitted keeps the current value, null clears it.
type OptionalTime struct {
	Value *time.Time
	Set   bool
}

func (o *OptionalTime) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}

	var value time.Time
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}
