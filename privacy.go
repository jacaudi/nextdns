package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// privacyAPIPath is the HTTP path for the privacy settings API.
const privacyAPIPath = "privacy"

// Privacy represents the privacy settings of a profile. A nil field is not
// sent, so Update keeps the server's value.
type Privacy struct {
	// Blocklists replaces the whole list when sent; use PrivacyBlocklists to
	// change one entry.
	Blocklists []*PrivacyBlocklist `json:"blocklists,omitempty"`
	// Natives replaces the whole list when sent; use PrivacyNatives to change
	// one entry.
	Natives           []*PrivacyNative `json:"natives,omitempty"`
	DisguisedTrackers *bool            `json:"disguisedTrackers,omitempty"`
	AllowAffiliate    *bool            `json:"allowAffiliate,omitempty"`
	RotatingAdDomains *bool            `json:"rotatingAdDomains,omitempty"`
}

// forWrite returns a copy of p without the read-only blocklist fields.
func (p *Privacy) forWrite() *Privacy {
	if p == nil {
		return nil
	}
	w := *p
	w.Blocklists = writeForms(p.Blocklists, (*PrivacyBlocklist).forWrite)
	return &w
}

// UpdatePrivacyRequest encapsulates the request for updating the privacy settings of a profile.
type UpdatePrivacyRequest struct {
	ProfileID string
	Privacy   *Privacy
}

// GetPrivacyRequest encapsulates the request for getting the privacy settings of a profile.
type GetPrivacyRequest struct {
	ProfileID string
}

// privacyResponse represents the NextDNS privacy settings service.
type privacyResponse struct {
	Privacy *Privacy `json:"data"`
}

// PrivacyService communicates with the NextDNS privacy settings API endpoint.
type PrivacyService struct {
	client *Client
}

// Get returns the privacy settings of a profile.
func (s *PrivacyService) Get(ctx context.Context, request *GetPrivacyRequest) (*Privacy, error) {
	if request == nil {
		return nil, fmt.Errorf("get privacy: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get privacy: %w", err)
	}

	var response privacyResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get privacy: %w", err)
	}

	return response.Privacy, nil
}

// Update updates the privacy settings of a profile.
func (s *PrivacyService) Update(ctx context.Context, request *UpdatePrivacyRequest) error {
	if request == nil {
		return fmt.Errorf("update privacy: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.Privacy.forWrite())
	if err != nil {
		return fmt.Errorf("update privacy: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update privacy: %w", err)
	}

	return nil
}
