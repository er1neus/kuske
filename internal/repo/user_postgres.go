package repo

import (
	"context"
	"database/sql"
	"fmt"
	"kuske/internal/domain"
	"time"

	"github.com/jmoiron/sqlx"
)

type UserPostgres struct {
	db *sqlx.DB
}

func NewUserPostgres(db *sqlx.DB) *UserPostgres {
	return &UserPostgres{db: db}
}

func (r *UserPostgres) Create(ctx context.Context, user *domain.User) error {
	query := `
	INSERT INTO users (username, email, phone, password)
	VALUES (:username, :email, :phone, :password)
	RETURNING id, created_at`

	rows, err := r.db.NamedQueryContext(ctx, query, user)
	if err != nil {
		return fmt.Errorf("UserPostgres.Create: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		return rows.Scan(&user.ID, &user.CreatedAt)
	}
	return nil
}

func (r *UserPostgres) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user, `SELECT * FROM users WHERE username = $1`, username)
	if err != nil {
		return nil, fmt.Errorf("UserPostgres.GetByUsername: %w", err)
	}
	return &user, nil
}

func (r *UserPostgres) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user, `SELECT * FROM users WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("UserPostgres.GetByID: %w", err)
	}
	return &user, nil
}

func (r *UserPostgres) SaveTelegramToken(ctx context.Context, userID int64, token string, exp time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET telegram_link_token=$1, telegram_token_exp=$2 WHERE id=$3`,
		token, exp, userID)
	return err
}

func (r *UserPostgres) GetByTelegramToken(ctx context.Context, token string) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user,
		`SELECT * FROM users WHERE telegram_link_token=$1`, token)
	if err != nil {
		return nil, fmt.Errorf("UserPostgres.GetByTelegramToken: %w", err)
	}
	return &user, nil
}

func (r *UserPostgres) SaveTelegramChatID(ctx context.Context, userID, chatID int64) error {
	var existingUserID int64
	err := r.db.GetContext(ctx, &existingUserID,
		`SELECT id FROM users WHERE telegram_chat_id = $1 AND id != $2 LIMIT 1`,
		chatID, userID)

	if err == nil {
		return fmt.Errorf("telegram_chat_id_already_used")
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("SaveTelegramChatID: check failed: %w", err)
	}

	_, err = r.db.ExecContext(ctx,
		`UPDATE users 
         SET telegram_chat_id = $1,
             telegram_link_token = NULL,
             telegram_token_exp = NULL
         WHERE id = $2`,
		chatID, userID)

	if err != nil {
		return fmt.Errorf("SaveTelegramChatID: update failed: %w", err)
	}
	return nil
}

func (r *UserPostgres) GetByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error) {
	var user domain.User
	err := r.db.GetContext(ctx, &user,
		`SELECT * FROM users WHERE telegram_chat_id=$1`, chatID)
	if err != nil {
		return nil, fmt.Errorf("UserPostgres.GetByTelegramChatID: %w", err)
	}
	return &user, nil
}

func (r *UserPostgres) ClearTelegramChatID(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users 
		 SET telegram_chat_id = NULL,
		     telegram_link_token = NULL,
		     telegram_token_exp = NULL
		 WHERE id = $1`,
		userID)
	if err != nil {
		return fmt.Errorf("UserPostgres.ClearTelegramChatID: %w", err)
	}
	return nil
}
