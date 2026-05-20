package repo

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/jmoiron/sqlx"
)

const registrationEnabledKey = "registration_enabled"

type AppSettingsPostgres struct {
	db *sqlx.DB
}

func NewAppSettingsPostgres(db *sqlx.DB) *AppSettingsPostgres {
	return &AppSettingsPostgres{db: db}
}

func (r *AppSettingsPostgres) IsRegistrationEnabled(ctx context.Context) (bool, error) {
	var raw string
	err := r.db.GetContext(ctx, &raw, `SELECT value FROM app_settings WHERE key = $1`, registrationEnabledKey)
	if err != nil {
		if err == sql.ErrNoRows {
			return true, nil
		}
		return false, fmt.Errorf("AppSettingsPostgres.IsRegistrationEnabled: %w", err)
	}

	enabled, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("AppSettingsPostgres.IsRegistrationEnabled parse: %w", err)
	}
	return enabled, nil
}

func (r *AppSettingsPostgres) SetRegistrationEnabled(ctx context.Context, enabled bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO app_settings (key, value, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (key) DO UPDATE
		SET value = EXCLUDED.value,
		    updated_at = NOW()`,
		registrationEnabledKey,
		strconv.FormatBool(enabled),
	)
	if err != nil {
		return fmt.Errorf("AppSettingsPostgres.SetRegistrationEnabled: %w", err)
	}
	return nil
}
