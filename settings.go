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
	var response settingsResponse
	if err := s.client.call(ctx, "get settings", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
	}

	return response.Settings, nil
}

// Update updates the settings of a profile.
func (s *SettingsService) Update(ctx context.Context, request *UpdateSettingsRequest) error {
	if request == nil {
		return fmt.Errorf("update settings: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsAPIPath)
	return s.client.call(ctx, "update settings", apiRequest{method: http.MethodPatch, path: path, body: request.Settings}, nil)
}
