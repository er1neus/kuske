package service

import (
	"context"
	"fmt"

	"kuske/internal/port"
)

type AppSettingsService struct {
	repo port.AppSettingsRepository
}

func NewAppSettingsService(repo port.AppSettingsRepository) *AppSettingsService {
	return &AppSettingsService{repo: repo}
}

func (s *AppSettingsService) IsRegistrationEnabled(ctx context.Context) (bool, error) {
	enabled, err := s.repo.IsRegistrationEnabled(ctx)
	if err != nil {
		return false, fmt.Errorf("AppSettingsService.IsRegistrationEnabled: %w", err)
	}
	return enabled, nil
}

func (s *AppSettingsService) SetRegistrationEnabled(ctx context.Context, enabled bool) error {
	if err := s.repo.SetRegistrationEnabled(ctx, enabled); err != nil {
		return fmt.Errorf("AppSettingsService.SetRegistrationEnabled: %w", err)
	}
	return nil
}

func (s *AppSettingsService) ToggleRegistrationEnabled(ctx context.Context) (bool, error) {
	enabled, err := s.IsRegistrationEnabled(ctx)
	if err != nil {
		return false, err
	}

	enabled = !enabled
	if err := s.SetRegistrationEnabled(ctx, enabled); err != nil {
		return false, err
	}
	return enabled, nil
}
