//nolint:dupl // twin of allowlist.go by design (same API, other noun); TestDenylistAllowlistStayInStep keeps them in step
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
	return s.client.call(ctx, "create denylist", apiRequest{method: http.MethodPut, path: path, body: request.Denylist}, nil)
}

// List returns the denylist of a profile.
func (s *DenylistService) List(ctx context.Context, request *ListDenylistRequest) ([]*DenylistEntry, error) {
	if request == nil {
		return nil, fmt.Errorf("list denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	var response denylistResponse
	if err := s.client.call(ctx, "list denylist", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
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
	return s.client.call(ctx, "update denylist", apiRequest{method: http.MethodPatch, path: path, body: body}, nil)
}

// Delete removes an entry from the denylist.
func (s *DenylistService) Delete(ctx context.Context, request *DeleteDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("delete denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistIDAPIPath(request.ID))
	return s.client.call(ctx, "delete denylist", apiRequest{method: http.MethodDelete, path: path}, nil)
}

// Add adds a single entry to the denylist.
func (s *DenylistService) Add(ctx context.Context, request *AddDenylistRequest) error {
	if request == nil {
		return fmt.Errorf("add denylist: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), denylistAPIPath)
	return s.client.call(ctx, "add denylist", apiRequest{method: http.MethodPost, path: path, body: request}, nil)
}

// denylistIDAPIPath returns the HTTP path for the denylist API.
func denylistIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", denylistAPIPath, escapeSegment(id))
}
