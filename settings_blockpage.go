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
	var response settingsBlockPageResponse
	if err := s.client.call(ctx, "get settings block page", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
	}

	return response.SettingsBlockPage, nil
}

// Update updates the settings block page of a profile.
func (s *SettingsBlockPageService) Update(ctx context.Context, request *UpdateSettingsBlockPageRequest) error {
	if request == nil {
		return fmt.Errorf("update settings block page: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsBlockPageAPIPath)
	return s.client.call(ctx, "update settings block page", apiRequest{method: http.MethodPatch, path: path, body: request.SettingsBlockPage}, nil)
}
