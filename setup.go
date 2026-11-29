package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// setupAPIPath is the HTTP path for the setup API.
const setupAPIPath = "setup"

// Setup represents the setup settings. It is read-only.
type Setup struct {
	IPv4     []string       `json:"ipv4"`
	IPv6     []string       `json:"ipv6"`
	LinkedIP *SetupLinkedIP `json:"linkedIp"`
	DNSCrypt string         `json:"dnscrypt"`
}

// GetSetupRequest encapsulates the request for getting the setup settings.
type GetSetupRequest struct {
	ProfileID string
}

// setupResponse represents the setup settings response.
type setupResponse struct {
	Setup *Setup `json:"data"`
}

// SetupService communicates with the NextDNS setup API endpoint.
type SetupService struct {
	client *Client
}

// Get returns the setup settings of a profile.
func (s *SetupService) Get(ctx context.Context, request *GetSetupRequest) (*Setup, error) {
	if request == nil {
		return nil, fmt.Errorf("get setup: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), setupAPIPath)
	var response setupResponse
	if err := s.client.call(ctx, "get setup", apiRequest{method: http.MethodGet, path: path, redactResponse: true}, &response); err != nil {
		return nil, err
	}

	return response.Setup, nil
}
