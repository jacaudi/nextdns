package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// settingsAPIPath is the HTTP path for the settings API.
const settingsAPIPath = "settings"

// Settings represents the settings of a profile. A nil field is not sent,
// so Update keeps the server's value.
type Settings struct {
	Logs        *SettingsLogs        `json:"logs,omitempty"`
	BlockPage   *SettingsBlockPage   `json:"blockPage,omitempty"`
	Performance *SettingsPerformance `json:"performance,omitempty"`
	Web3        *bool                `json:"web3,omitempty"`
	BAV         *bool                `json:"bav,omitempty"`
	// CSAM enables CSAM blocking.
	CSAM *bool `json:"csam,omitempty"`
}

// UpdateSettingsRequest encapsulates the request for updating the settings of a profile.
type UpdateSettingsRequest struct {
	ProfileID string
	Settings  *Settings
}

// GetSettingsRequest encapsulates the request for getting the settings of a profile.
type GetSettingsRequest struct {
	ProfileID string
}

// settingsResponse represents the settings response.
type settingsResponse struct {
	Settings *Settings `json:"data"`
}

// SettingsService communicates with the NextDNS settings API endpoint.
type SettingsService struct {
	client *Client
}

// Get returns the settings of a profile.
func (s *SettingsService) Get(ctx context.Context, request *GetSettingsRequest) (*Settings, error) {
	if request == nil {
		return nil, fmt.Errorf("get settings: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get settings: %w", err)
	}

	var response settingsResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get settings: %w", err)
	}

	return response.Settings, nil
}

// Update updates the settings of a profile.
func (s *SettingsService) Update(ctx context.Context, request *UpdateSettingsRequest) error {
	if request == nil {
		return fmt.Errorf("update settings: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.Settings)
	if err != nil {
		return fmt.Errorf("update settings: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update settings: %w", err)
	}

	return nil
}
