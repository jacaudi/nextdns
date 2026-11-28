package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// settingsLogsAPIPath is the HTTP path for the settings logs API.
const settingsLogsAPIPath = "settings/logs"

// SettingsLogsDrop represents the settings logs privacy adjustments of a profile.
type SettingsLogsDrop struct {
	IP     *bool `json:"ip,omitempty"`
	Domain *bool `json:"domain,omitempty"`
}

// SettingsLogs represents the settings logs of a profile. A nil field is not
// sent, so Update keeps the server's value.
type SettingsLogs struct {
	Enabled   *bool             `json:"enabled,omitempty"`
	Drop      *SettingsLogsDrop `json:"drop,omitempty"`
	Retention *LogRetention     `json:"retention,omitempty"`
	Location  *LogLocation      `json:"location,omitempty"`
}

// GetSettingsLogsRequest encapsulates the request for getting the settings logs of a profile.
type GetSettingsLogsRequest struct {
	ProfileID string
}

// UpdateSettingsLogsRequest encapsulates the request for updating the settings logs of a profile.
type UpdateSettingsLogsRequest struct {
	ProfileID    string
	SettingsLogs *SettingsLogs
}

// settingsLogsResponse represents the settings logs response.
type settingsLogsResponse struct {
	SettingsLogs *SettingsLogs `json:"data"`
}

// SettingsLogsService communicates with the NextDNS settings logs API endpoint.
type SettingsLogsService struct {
	client *Client
}

// Get returns the settings logs of a profile.
func (s *SettingsLogsService) Get(ctx context.Context, request *GetSettingsLogsRequest) (*SettingsLogs, error) {
	if request == nil {
		return nil, fmt.Errorf("get settings logs: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsLogsAPIPath)
	var response settingsLogsResponse
	if err := s.client.call(ctx, "get settings logs", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
	}

	return response.SettingsLogs, nil
}

// Update updates the settings logs of a profile.
func (s *SettingsLogsService) Update(ctx context.Context, request *UpdateSettingsLogsRequest) error {
	if request == nil {
		return fmt.Errorf("update settings logs: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsLogsAPIPath)
	return s.client.call(ctx, "update settings logs", apiRequest{method: http.MethodPatch, path: path, body: request.SettingsLogs}, nil)
}
