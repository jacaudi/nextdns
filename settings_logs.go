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
	IP     bool `json:"ip"`
	Domain bool `json:"domain"`
}

// SettingsLogs represents the settings logs of a profile.
type SettingsLogs struct {
	Enabled   bool              `json:"enabled"`
	Drop      *SettingsLogsDrop `json:"drop,omitempty"`
	Retention LogRetention      `json:"retention,omitempty"`
	Location  string            `json:"location,omitempty"`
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
		return nil, errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsLogsAPIPath)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get the logs settings: %w", err)
	}

	response := settingsLogsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making a request to get the logs settings: %w", err)
	}

	return response.SettingsLogs, nil
}

// Update updates the settings logs of a profile.
func (s *SettingsLogsService) Update(ctx context.Context, request *UpdateSettingsLogsRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsLogsAPIPath)
	req, err := s.client.newRequest(http.MethodPatch, path, nil, request.SettingsLogs)
	if err != nil {
		return fmt.Errorf("error creating request to update the logs settings: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making a request to update the logs settings: %w", err)
	}

	return nil
}
