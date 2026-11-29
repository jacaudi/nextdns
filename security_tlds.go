package nextdns //nolint:dupl // shares its shape with privacy_natives.go by coincidence; this suppression goes when the deprecated SecurityTLDsService is removed

import (
	"context"
	"fmt"
	"net/http"
)

// securityTldsAPIPath is the HTTP path for the security TLDs API.
const securityTldsAPIPath = "security/tlds"

// securityTldsIDAPIPath returns the HTTP path for a specific security TLD.
func securityTldsIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", securityTldsAPIPath, escapeSegment(id))
}

// SecurityTLD represents a blocked TLD of a profile.
type SecurityTLD struct {
	ID string `json:"id"`
}

// CreateSecurityTLDsRequest encapsulates the request for creating a security TLDs list.
type CreateSecurityTLDsRequest struct {
	ProfileID    string
	SecurityTLDs []*SecurityTLD
}

// ListSecurityTLDsRequest encapsulates the request for getting a security TLDs list.
type ListSecurityTLDsRequest struct {
	ProfileID string
}

// AddSecurityTLDsRequest encapsulates the request for adding a single security TLD entry.
type AddSecurityTLDsRequest struct {
	ProfileID string `json:"-"`
	ID        string `json:"id"`
	Active    *bool  `json:"active,omitempty"`
}

// UpdateSecurityTLDsRequest encapsulates the request for updating a security TLD.
type UpdateSecurityTLDsRequest struct {
	ProfileID string
	TLDID     string
	Active    *bool `json:"active,omitempty"`
}

// DeleteSecurityTLDsRequest encapsulates the request for deleting a security TLD.
type DeleteSecurityTLDsRequest struct {
	ProfileID string
	TLDID     string
}

// securityTLDsResponse represents the security TLDs response.
type securityTLDsResponse struct {
	SecurityTLDs []*SecurityTLD `json:"data"`
}

// SecurityTLDsService communicates with the NextDNS security TLDs API endpoint.
//
// Deprecated: NextDNS deprecated manual TLD blocking; block a TLD with a Denylist entry (for example ID "zip"). The endpoints stay available with no scheduled removal date.
type SecurityTLDsService struct {
	client *Client
}

// Create creates a security TLDs list.
func (s *SecurityTLDsService) Create(ctx context.Context, request *CreateSecurityTLDsRequest) error {
	if request == nil {
		return fmt.Errorf("create security tlds: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityTldsAPIPath)
	return s.client.call(ctx, "create security tlds", apiRequest{method: http.MethodPut, path: path, body: request.SecurityTLDs}, &securityTLDsResponse{})
}

// List returns a security TLDs list.
func (s *SecurityTLDsService) List(ctx context.Context, request *ListSecurityTLDsRequest) ([]*SecurityTLD, error) {
	if request == nil {
		return nil, fmt.Errorf("list security tlds: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityTldsAPIPath)
	var response securityTLDsResponse
	if err := s.client.call(ctx, "list security tlds", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
	}

	return response.SecurityTLDs, nil
}

// Add adds a single TLD to the blocked list.
func (s *SecurityTLDsService) Add(ctx context.Context, request *AddSecurityTLDsRequest) error {
	if request == nil {
		return fmt.Errorf("add security tlds: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityTldsAPIPath)
	return s.client.call(ctx, "add security tlds", apiRequest{method: http.MethodPost, path: path, body: request}, nil)
}

// Update modifies a single TLD entry.
func (s *SecurityTLDsService) Update(ctx context.Context, request *UpdateSecurityTLDsRequest) error {
	if request == nil {
		return fmt.Errorf("update security tlds: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityTldsIDAPIPath(request.TLDID))
	body := struct {
		Active *bool `json:"active,omitempty"`
	}{
		Active: request.Active,
	}
	return s.client.call(ctx, "update security tlds", apiRequest{method: http.MethodPatch, path: path, body: body}, nil)
}

// Delete removes a single TLD from the blocked list.
func (s *SecurityTLDsService) Delete(ctx context.Context, request *DeleteSecurityTLDsRequest) error {
	if request == nil {
		return fmt.Errorf("delete security tlds: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityTldsIDAPIPath(request.TLDID))
	return s.client.call(ctx, "delete security tlds", apiRequest{method: http.MethodDelete, path: path}, nil)
}
