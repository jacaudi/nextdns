package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// setupLinkedIPAPIPath is the HTTP path for the setup linked IP API.
const setupLinkedIPAPIPath = "setup/linkedip"

// SetupLinkedIP represents the linked IP configuration settings for a NextDNS
// profile. Only DDNS is writable; Update never sends the other fields.
type SetupLinkedIP struct {
	Servers []string `json:"servers,omitempty"`
	IP      string   `json:"ip,omitempty"`
	// DDNS is the hostname whose address is linked. On read, nil means none.
	// On Update, nil leaves it unchanged. Clearing DDNS through the API is
	// unverified.
	DDNS        *string `json:"ddns,omitempty"`
	UpdateToken string  `json:"updateToken,omitempty"`
}

// forWrite returns a copy of l holding only DDNS.
func (l *SetupLinkedIP) forWrite() *SetupLinkedIP {
	if l == nil {
		return nil
	}
	return &SetupLinkedIP{DDNS: l.DDNS}
}

// GetSetupLinkedIPRequest encapsulates the request for getting the setup linked ip settings of a profile.
type GetSetupLinkedIPRequest struct {
	ProfileID string
}

// UpdateSetupLinkedIPRequest encapsulates the request for updating the setup linked ip of a profile.
type UpdateSetupLinkedIPRequest struct {
	ProfileID     string
	SetupLinkedIP *SetupLinkedIP
}

// SetupLinkedIPResponse represents the setup linked ip response.
type setupLinkedIPResponse struct {
	SetupLinkedIP *SetupLinkedIP `json:"data"`
}

// SetupLinkedIPService communicates with the NextDNS setup linked ip API endpoint.
type SetupLinkedIPService struct {
	client *Client
}

// Get returns the setup linked ip of a profile.
func (s *SetupLinkedIPService) Get(ctx context.Context, request *GetSetupLinkedIPRequest) (*SetupLinkedIP, error) {
	if request == nil {
		return nil, fmt.Errorf("get setup linked ip: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), setupLinkedIPAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get setup linked ip: %w", err)
	}

	var response setupLinkedIPResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get setup linked ip: %w", err)
	}

	return response.SetupLinkedIP, nil
}

// Update updates the setup linked ip of a profile.
func (s *SetupLinkedIPService) Update(ctx context.Context, request *UpdateSetupLinkedIPRequest) error {
	if request == nil {
		return fmt.Errorf("update setup linked ip: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), setupLinkedIPAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.SetupLinkedIP.forWrite())
	if err != nil {
		return fmt.Errorf("update setup linked ip: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update setup linked ip: %w", err)
	}

	return nil
}
