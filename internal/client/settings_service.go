package client

import (
	"context"
	"net/http"
)

type AppSettingsService struct {
	api *API
}

type registrationSettingResponse struct {
	Enabled bool `json:"enabled"`
}

func (s *AppSettingsService) IsRegistrationEnabled(ctx context.Context) (bool, error) {
	var res registrationSettingResponse
	if err := s.api.do(ctx, http.MethodGet, "/internal/settings/registration", nil, &res); err != nil {
		return false, err
	}
	return res.Enabled, nil
}

func (s *AppSettingsService) ToggleRegistrationEnabled(ctx context.Context) (bool, error) {
	var res registrationSettingResponse
	if err := s.api.do(ctx, http.MethodPost, "/internal/settings/registration/toggle", nil, &res); err != nil {
		return false, err
	}
	return res.Enabled, nil
}
