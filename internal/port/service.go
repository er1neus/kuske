package port

import (
	"context"
	"kuske/internal/domain"
	"time"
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
	SetRegistrationEnabled(ctx context.Context, enabled bool) error
	ToggleRegistrationEnabled(ctx context.Context) (bool, error)
}

type TaskService interface {
	Create(ctx context.Context, userID int64, req CreateTaskRequest) (*domain.Task, error)
	List(ctx context.Context, userID int64) ([]domain.Task, error)
	Update(ctx context.Context, userID int64, req UpdateTaskRequest) (*domain.Task, error)
	Delete(ctx context.Context, id, userID int64) error
}

type CreateTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Urgency     int        `json:"urgency"`
	Complexity  int        `json:"complexity"`
	Motivation  int        `json:"motivation"`
	Deadline    *time.Time `json:"deadline"`
}

type UpdateTaskRequest struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Urgency        int        `json:"urgency"`
	Complexity     int        `json:"complexity"`
	Motivation     int        `json:"motivation"`
	Deadline       *time.Time `json:"deadline"`
	ScheduledDate  *time.Time `json:"scheduled_date"`
	Status         string     `json:"status"`
	ManuallyPlaced bool       `json:"manually_placed"`
}
