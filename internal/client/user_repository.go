package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"kuske/internal/domain"
)

type UserRepository struct {
	api *API
}

type internalUserResponse struct {
	ID               int64      `json:"id"`
	Username         string     `json:"username"`
	Email            string     `json:"email"`
	Phone            string     `json:"phone"`
	TelegramChatID   *int64     `json:"telegram_chat_id"`
	TelegramToken    *string    `json:"telegram_token"`
	TelegramTokenExp *time.Time `json:"telegram_token_exp"`
	CreatedAt        time.Time  `json:"created_at"`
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

func (u internalUserResponse) toDomain() *domain.User {
	return &domain.User{
		ID:               u.ID,
		Username:         u.Username,
		Email:            u.Email,
		Phone:            u.Phone,
		TelegramChatID:   u.TelegramChatID,
		TelegramToken:    u.TelegramToken,
		TelegramTokenExp: u.TelegramTokenExp,
		CreatedAt:        u.CreatedAt,
	}
}
