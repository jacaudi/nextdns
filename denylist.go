//nolint:dupl // Denylist and Allowlist are separate API resources with the same shape; a shared generic is out of scope
package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// denylistAPIPath is the HTTP path for the denylist API.
const denylistAPIPath = "denylist"

// DenylistEntry is one entry of a profile's denylist.
type DenylistEntry struct {
	ID     string `json:"id,omitempty"`
	Active *bool  `json:"active,omitempty"`
}

// CreateDenylistRequest encapsulates the request for creating a denylist.
type CreateDenylistRequest struct {
	ProfileID string
	Denylist  []*DenylistEntry
}

// ListDenylistRequest encapsulates the request for getting a denylist.
type ListDenylistRequest struct {
	ProfileID string
}

// UpdateDenylistRequest encapsulates the request for updating a denylist.
type UpdateDenylistRequest struct {
	ProfileID string
	ID        string
	Denylist  *DenylistEntry
}

// DeleteDenylistRequest encapsulates the request for deleting a denylist entry.
type DeleteDenylistRequest struct {
	ProfileID string
	ID        string
}

// AddDenylistRequest encapsulates the request for adding a single denylist entry.
type AddDenylistRequest struct {
	ProfileID string `json:"-"`
	ID        string `json:"id"`
	Active    *bool  `json:"active,omitempty"`
}

// denylistResponse represents the denylist response.
type denylistResponse struct {
	Denylist []*DenylistEntry `json:"data"`
}

// DenylistService communicates with the NextDNS denylist API endpoint.
type DenylistService struct {
	client *Client
}

// Create creates a denylist for a profile.
func (s *DenylistService) Create(ctx context.Context, request *CreateDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("create denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPut, path, nil, request.Denylist)
	if err != nil {
		return fmt.Errorf("create denylist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("create denylist: %w", err)
	}

	return nil
}

// List returns the denylist of a profile.
func (s *DenylistService) List(ctx context.Context, request *ListDenylistRequest) ([]*DenylistEntry, error) {
	if request == nil {
		return nil, fmt.Errorf("list denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("list denylist: %w", err)
	}

	var response denylistResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("list denylist: %w", err)
	}

	return response.Denylist, nil
}

// Update updates a denylist of a profile.
func (s *DenylistService) Update(ctx context.Context, request *UpdateDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("update denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistIDAPIPath(request.ID))
	var body *DenylistEntry
	if e := request.Denylist; e != nil {
		w := *e
		w.ID = "" // the path carries it
		body = &w
	}
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, body)
	if err != nil {
		return fmt.Errorf("update denylist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update denylist: %w", err)
	}

	return nil
}

// Delete removes an entry from the denylist.
func (s *DenylistService) Delete(ctx context.Context, request *DeleteDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("delete denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistIDAPIPath(request.ID))
	req, err := s.client.newRequest(ctx, http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("delete denylist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("delete denylist: %w", err)
	}

	return nil
}

// Add adds a single entry to the denylist.
func (s *DenylistService) Add(ctx context.Context, request *AddDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("add denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPost, path, nil, request)
	if err != nil {
		return fmt.Errorf("add denylist: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("add denylist: %w", err)
	}

	return nil
}

// denylistIDAPIPath returns the HTTP path for the denylist API.
func denylistIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", denylistAPIPath, escapeSegment(id))
}
