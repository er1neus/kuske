package domain

import "time"

type User struct {
	ID               int64      `json:"id"          db:"id"`
	Username         string     `json:"username"    db:"username"`
	FullName         string     `json:"full_name"   db:"full_name"`
	Email            string     `json:"email"       db:"email"`
	Phone            string     `json:"phone"       db:"phone"`
	Password         string     `json:"-"           db:"password"`
	TelegramChatID   *int64     `json:"telegram_chat_id"   db:"telegram_chat_id"`
	TelegramToken    *string    `json:"-"           db:"telegram_link_token"`
	TelegramTokenExp *time.Time `json:"-"           db:"telegram_token_exp"`
	CreatedAt        time.Time  `json:"created_at"  db:"created_at"`
}
