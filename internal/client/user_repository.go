package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"kuske/internal/domain"
)

var errUnsupported = errors.New("operation is not supported by internal API client")

type UserRepository struct {
	api *API
}

type internalUserResponse struct {
	ID               int64      `json:"id"`
	Username         string     `json:"username"`
	FullName         string     `json:"full_name"`
	Email            string     `json:"email"`
	Phone            string     `json:"phone"`
	TelegramChatID   *int64     `json:"telegram_chat_id"`
	TelegramToken    *string    `json:"telegram_token"`
	TelegramTokenExp *time.Time `json:"telegram_token_exp"`
	CreatedAt        time.Time  `json:"created_at"`
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	return errUnsupported
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	return nil, errUnsupported
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return nil, errUnsupported
}

func (r *UserRepository) SaveTelegramToken(ctx context.Context, userID int64, token string, exp time.Time) error {
	return errUnsupported
}

func (r *UserRepository) GetByTelegramToken(ctx context.Context, token string) (*domain.User, error) {
	var res internalUserResponse
	path := "/internal/users/telegram-token/" + url.PathEscape(token)
	if err := r.api.do(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, err
	}
	return res.toDomain(), nil
}

func (r *UserRepository) SaveTelegramChatID(ctx context.Context, userID int64, chatID int64) error {
	path := fmt.Sprintf("/internal/users/%d/telegram-chat", userID)
	return r.api.do(ctx, http.MethodPut, path, map[string]int64{"chat_id": chatID}, nil)
}

func (r *UserRepository) GetByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error) {
	var res internalUserResponse
	path := fmt.Sprintf("/internal/users/telegram-chat/%d", chatID)
	if err := r.api.do(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, err
	}
	return res.toDomain(), nil
}

func (r *UserRepository) ClearTelegramChatID(ctx context.Context, userID int64) error {
	return errUnsupported
}

func (u internalUserResponse) toDomain() *domain.User {
	return &domain.User{
		ID:               u.ID,
		Username:         u.Username,
		FullName:         u.FullName,
		Email:            u.Email,
		Phone:            u.Phone,
		TelegramChatID:   u.TelegramChatID,
		TelegramToken:    u.TelegramToken,
		TelegramTokenExp: u.TelegramTokenExp,
		CreatedAt:        u.CreatedAt,
	}
}
