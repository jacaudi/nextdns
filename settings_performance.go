package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// settingsPerformanceAPIPath is the HTTP path for the settings performance API.
const settingsPerformanceAPIPath = "settings/performance"

// SettingsPerformance represents the settings performance of a profile. A
// nil field is not sent, so Update keeps the server's value.
type SettingsPerformance struct {
	ECS             *bool `json:"ecs,omitempty"`
	CacheBoost      *bool `json:"cacheBoost,omitempty"`
	CNAMEFlattening *bool `json:"cnameFlattening,omitempty"`
}

// GetSettingsPerformanceRequest encapsulates the request for getting the settings performance of a profile.
type GetSettingsPerformanceRequest struct {
	ProfileID string
}

// UpdateSettingsPerformanceRequest encapsulates the request for updating the settings performance of a profile.
type UpdateSettingsPerformanceRequest struct {
	ProfileID           string
	SettingsPerformance *SettingsPerformance
}

// settingsPerformanceResponse represents the settings performance response.
type settingsPerformanceResponse struct {
	SettingsPerformance *SettingsPerformance `json:"data"`
}

// SettingsPerformanceService communicates with the NextDNS settings performance API endpoint.
type SettingsPerformanceService struct {
	client *Client
}

// Get returns the performance settings of a profile.
func (s *SettingsPerformanceService) Get(ctx context.Context, request *GetSettingsPerformanceRequest) (*SettingsPerformance, error) {
	if request == nil {
		return nil, fmt.Errorf("get settings performance: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsPerformanceAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get settings performance: %w", err)
	}

	var response settingsPerformanceResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get settings performance: %w", err)
	}

	return response.SettingsPerformance, nil
}

// Update updates the performance settings of a profile.
func (s *SettingsPerformanceService) Update(ctx context.Context, request *UpdateSettingsPerformanceRequest) error {
	if request == nil {
		return fmt.Errorf("update settings performance: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), settingsPerformanceAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.SettingsPerformance)
	if err != nil {
		return fmt.Errorf("update settings performance: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update settings performance: %w", err)
	}

	return nil
}
