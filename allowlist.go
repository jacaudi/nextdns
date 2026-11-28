//nolint:dupl // Allowlist and Denylist are separate API resources with the same shape; a shared generic is out of scope
package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// allowlistAPIPath is the HTTP path for the allowlist API.
const allowlistAPIPath = "allowlist"

// AllowlistEntry is one entry of a profile's allowlist.
type AllowlistEntry struct {
	ID     string `json:"id,omitempty"`
	Active *bool  `json:"active,omitempty"`
}

// CreateAllowlistRequest encapsulates the request for creating an allowlist.
type CreateAllowlistRequest struct {
	ProfileID string
	Allowlist []*AllowlistEntry
}

// ListAllowlistRequest encapsulates the request for getting an allowlist.
type ListAllowlistRequest struct {
	ProfileID string
}

// UpdateAllowlistRequest encapsulates the request for updating an allowlist.
type UpdateAllowlistRequest struct {
	ProfileID string
	ID        string
	Allowlist *AllowlistEntry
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

// allowlistResponse represents the allowlist response.
type allowlistResponse struct {
	Allowlist []*AllowlistEntry `json:"data"`
}

// AllowlistService communicates with the NextDNS allowlist API endpoint.
type AllowlistService struct {
	client *Client
}

// Create creates an allowlist for a profile.
func (s *AllowlistService) Create(ctx context.Context, request *CreateAllowlistRequest) error {
	if request == nil {
		return fmt.Errorf("create allowlist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPut, path, nil, request.Allowlist)
	if err != nil {
		return fmt.Errorf("create allowlist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("create allowlist: %w", err)
	}

	return nil
}

// List returns the allowlist of a profile.
func (s *AllowlistService) List(ctx context.Context, request *ListAllowlistRequest) ([]*AllowlistEntry, error) {
	if request == nil {
		return nil, fmt.Errorf("list allowlist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("list allowlist: %w", err)
	}

	var response allowlistResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("list allowlist: %w", err)
	}

	return response.Allowlist, nil
}

// Update updates an allowlist of a profile.
func (s *AllowlistService) Update(ctx context.Context, request *UpdateAllowlistRequest) error {
	if request == nil {
		return fmt.Errorf("update allowlist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistIDAPIPath(request.ID))
	var body *AllowlistEntry
	if e := request.Allowlist; e != nil {
		w := *e
		w.ID = "" // the path carries it
		body = &w
	}
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, body)
	if err != nil {
		return fmt.Errorf("update allowlist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update allowlist: %w", err)
	}

	return nil
}

// Delete removes an entry from the allowlist.
func (s *AllowlistService) Delete(ctx context.Context, request *DeleteAllowlistRequest) error {
	if request == nil {
		return fmt.Errorf("delete allowlist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistIDAPIPath(request.ID))
	req, err := s.client.newRequest(ctx, http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("delete allowlist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("delete allowlist: %w", err)
	}

	return nil
}

// Add adds a single entry to the allowlist.
func (s *AllowlistService) Add(ctx context.Context, request *AddAllowlistRequest) error {
	if request == nil {
		return fmt.Errorf("add allowlist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), allowlistAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPost, path, nil, request)
	if err != nil {
		return fmt.Errorf("add allowlist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("add allowlist: %w", err)
	}

	return nil
}

// allowlistIDAPIPath returns the HTTP path for the allowlist API.
func allowlistIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", allowlistAPIPath, escapeSegment(id))
}
