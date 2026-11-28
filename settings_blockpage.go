package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// settingsBlockPageAPIPath is the HTTP path for the settings block page API.
const settingsBlockPageAPIPath = "settings/blockPage"

// SettingsBlockPage represents the settings block page of a profile.
type SettingsBlockPage struct {
	Enabled *bool `json:"enabled,omitempty"`
}

// GetSettingsBlockPageRequest encapsulates the request for getting the settings block page of a profile.
type GetSettingsBlockPageRequest struct {
	ProfileID string
}

// UpdateSettingsBlockPageRequest encapsulates the request for updating the settings block page of a profile.
type UpdateSettingsBlockPageRequest struct {
	ProfileID         string
	SettingsBlockPage *SettingsBlockPage
}

// settingsBlockPageResponse represents the settings block page response.
type settingsBlockPageResponse struct {
	SettingsBlockPage *SettingsBlockPage `json:"data"`
}

// SettingsBlockPageService communicates with the NextDNS settings block page API endpoint.
type SettingsBlockPageService struct {
	client *Client
}

// Get returns the settings block page of a profile.
func (s *SettingsBlockPageService) Get(ctx context.Context, request *GetSettingsBlockPageRequest) (*SettingsBlockPage, error) {
	if request == nil {
		return nil, fmt.Errorf("get settings block page: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsBlockPageAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get settings block page: %w", err)
	}

	var response settingsBlockPageResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get settings block page: %w", err)
	}

	return response.SettingsBlockPage, nil
}

// Update updates the settings block page of a profile.
func (s *SettingsBlockPageService) Update(ctx context.Context, request *UpdateSettingsBlockPageRequest) error {
	if request == nil {
		return fmt.Errorf("update settings block page: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsBlockPageAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.SettingsBlockPage)
	if err != nil {
		return fmt.Errorf("update settings block page: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update settings block page: %w", err)
	}

	return nil
}
