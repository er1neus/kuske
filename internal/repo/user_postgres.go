package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"kuske/internal/domain"
	"kuske/internal/port"

	"github.com/jackc/pgx/v5/pgconn"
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
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at`

	if err := r.db.QueryRowContext(ctx, query,
		user.Username,
		user.Email,
		user.Phone,
		user.Password,
	).Scan(&user.ID, &user.CreatedAt); err != nil {
		return fmt.Errorf("UserPostgres.Create: %w", err)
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
	result, err := r.db.ExecContext(ctx,
		`UPDATE users SET telegram_link_token=$1, telegram_token_exp=$2 WHERE id=$3`,
		token, exp, userID)
	if err != nil {
		return fmt.Errorf("UserPostgres.SaveTelegramToken: %w", err)
	}
	if err := requireOneRow(result); err != nil {
		return fmt.Errorf("UserPostgres.SaveTelegramToken: %w", err)
	}
	return nil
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
	result, err := r.db.ExecContext(ctx,
		`UPDATE users 
         SET telegram_chat_id = $1,
             telegram_link_token = NULL,
             telegram_token_exp = NULL
         WHERE id = $2`,
		chatID, userID)

	if err != nil {
		if isTelegramChatIDConflict(err) {
			return fmt.Errorf("SaveTelegramChatID: %w", port.ErrTelegramChatIDAlreadyInUse)
		}
		return fmt.Errorf("SaveTelegramChatID: update failed: %w", err)
	}
	if err := requireOneRow(result); err != nil {
		return fmt.Errorf("SaveTelegramChatID: %w", err)
	}
	return nil
}

func isTelegramChatIDConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "uk_telegram_chat_id"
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
	result, err := r.db.ExecContext(ctx,
		`UPDATE users 
		 SET telegram_chat_id = NULL,
		     telegram_link_token = NULL,
		     telegram_token_exp = NULL
		 WHERE id = $1`,
		userID)
	if err != nil {
		return fmt.Errorf("UserPostgres.ClearTelegramChatID: %w", err)
	}
	if err := requireOneRow(result); err != nil {
		return fmt.Errorf("UserPostgres.ClearTelegramChatID: %w", err)
	}
	return nil
}
