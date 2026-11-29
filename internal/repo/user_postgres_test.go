package repo

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsTelegramChatIDConflict(t *testing.T) {
	conflict := &pgconn.PgError{
		Code:           "23505",
		ConstraintName: "uk_telegram_chat_id",
	}
	if !isTelegramChatIDConflict(conflict) {
		t.Fatal("expected Telegram chat ID conflict")
	}

	otherConstraint := &pgconn.PgError{Code: "23505", ConstraintName: "users_email_key"}
	if isTelegramChatIDConflict(otherConstraint) {
		t.Fatal("different unique constraint was treated as Telegram conflict")
	}

	if isTelegramChatIDConflict(errors.New("network error")) {
		t.Fatal("non-PostgreSQL error was treated as Telegram conflict")
	}
}
