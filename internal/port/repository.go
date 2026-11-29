package port

import (
	"context"
	"kuske/internal/domain"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	SaveTelegramToken(ctx context.Context, userID int64, token string, exp time.Time) error
	GetByTelegramToken(ctx context.Context, token string) (*domain.User, error)
	SaveTelegramChatID(ctx context.Context, userID int64, chatID int64) error
	GetByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error)
	ClearTelegramChatID(ctx context.Context, userID int64) error
}

type AppSettingsRepository interface {
	IsRegistrationEnabled(ctx context.Context) (bool, error)
	SetRegistrationEnabled(ctx context.Context, enabled bool) error
}

type TaskRepository interface {
	CreateWithSchedule(ctx context.Context, task *domain.Task, rescheduled []domain.Task) error
	GetAllByUserID(ctx context.Context, userID int64) ([]domain.Task, error)
	GetByID(ctx context.Context, id, userID int64) (*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id, userID int64) error
	DeleteOldCompleted(ctx context.Context, daysAfterDone int) error
}
