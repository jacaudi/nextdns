//nolint:dupl // Allowlist and Denylist are separate API resources with the same shape; a shared generic is out of scope
package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// allowlistAPIPath is the HTTP path for the allowlist API.
const allowlistAPIPath = "allowlist"

// Allowlist represents the allow list of a profile.
type Allowlist struct {
	ID     string `json:"id,omitempty"`
	Active bool   `json:"active"`
}

// CreateAllowlistRequest encapsulates the request for creating an allowlist.
type CreateAllowlistRequest struct {
	ProfileID string
	Allowlist []*Allowlist
}

// ListAllowlistRequest encapsulates the request for getting an allowlist.
type ListAllowlistRequest struct {
	ProfileID string
}

// UpdateAllowlistRequest encapsulates the request for updating an allowlist.
type UpdateAllowlistRequest struct {
	ProfileID string
	ID        string
	Allowlist *Allowlist
}

// DeleteAllowlistRequest encapsulates the request for deleting an allowlist entry.
type DeleteAllowlistRequest struct {
	ProfileID string
	ID        string
}

// AddAllowlistRequest encapsulates the request for adding a single allowlist entry.
type AddAllowlistRequest struct {
	ProfileID string `json:"-"`
	ID        string `json:"id"`
	Active    *bool  `json:"active,omitempty"`
}

// AllowlistService is an interface for communicating with the NextDNS allowlist API endpoint.
type AllowlistService interface {
	Create(context.Context, *CreateAllowlistRequest) error
	List(context.Context, *ListAllowlistRequest) ([]*Allowlist, error)
	Update(context.Context, *UpdateAllowlistRequest) error
	Delete(context.Context, *DeleteAllowlistRequest) error
	Add(context.Context, *AddAllowlistRequest) error
}

// allowlistResponse represents the allowlist response.
type allowlistResponse struct {
	Allowlist []*Allowlist `json:"data"`
}

// privacyService represents the NextDNS allowlist service.
type allowlistService struct {
	client *Client
}

var _ AllowlistService = &allowlistService{}

// NewAllowlistService returns a new NextDNS allowlist service.
func NewAllowlistService(client *Client) AllowlistService {
	return &allowlistService{
		client: client,
	}
}

// Create creates an allowlist for a profile.
func (s *allowlistService) Create(ctx context.Context, request *CreateAllowlistRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistAPIPath)
	req, err := s.client.newRequest(http.MethodPut, path, nil, request.Allowlist)
	if err != nil {
		return fmt.Errorf("error creating request to create an allow list: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making a request to create an allow list: %w", err)
	}

	return nil
}

// List returns the allowlist of a profile.
func (s *allowlistService) List(ctx context.Context, request *ListAllowlistRequest) ([]*Allowlist, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistAPIPath)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to list the allow list: %w", err)
	}

	response := allowlistResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making a request to list the allow list: %w", err)
	}

	return response.Allowlist, nil
}

// Update updates an allowlist of a profile.
func (s *allowlistService) Update(ctx context.Context, request *UpdateAllowlistRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistIDAPIPath(request.ID))
	req, err := s.client.newRequest(http.MethodPatch, path, nil, request.Allowlist)
	if err != nil {
		return fmt.Errorf("error creating request to update the allow list id %s: %w", request.ID, err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making a request to update the allow list id %s: %w", request.ID, err)
	}

	return nil
}

// Delete removes an entry from the allowlist.
func (s *allowlistService) Delete(ctx context.Context, request *DeleteAllowlistRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistIDAPIPath(request.ID))
	req, err := s.client.newRequest(http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("error creating request to delete allow list entry %s: %w", request.ID, err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making request to delete allow list entry %s: %w", request.ID, err)
	}

	return nil
}

// Add adds a single entry to the allowlist.
func (s *allowlistService) Add(ctx context.Context, request *AddAllowlistRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistAPIPath)
	req, err := s.client.newRequest(http.MethodPost, path, nil, request)
	if err != nil {
		return fmt.Errorf("error creating request to add allow list entry %s: %w", request.ID, err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making request to add allow list entry %s: %w", request.ID, err)
	}

	return nil
}

// allowlistIDAPIPath returns the HTTP path for the allowlist API.
func allowlistIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", allowlistAPIPath, escapeSegment(id))
}
