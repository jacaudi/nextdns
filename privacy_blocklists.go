package nextdns

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// privacyBlocklistsAPIPath is the HTTP path for the privacy blocklist API.
const privacyBlocklistsAPIPath = "privacy/blocklists"

// privacyBlocklistsIDAPIPath returns the HTTP path for a specific privacy blocklist.
func privacyBlocklistsIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", privacyBlocklistsAPIPath, escapeSegment(id))
}

// PrivacyBlocklist represents a privacy blocklist of a profile. Only ID is
// sent; the other fields are read-only.
type PrivacyBlocklist struct {
	ID          string     `json:"id"`
	Name        *string    `json:"name,omitempty"`
	Website     *string    `json:"website,omitempty"`
	Entries     int        `json:"entries,omitzero"`
	UpdatedOn   *time.Time `json:"updatedOn,omitempty"`
	Description string     `json:"description,omitempty"`
}

// forWrite returns a copy of b with only its ID.
func (b *PrivacyBlocklist) forWrite() *PrivacyBlocklist {
	if b == nil {
		return nil
	}
	return &PrivacyBlocklist{ID: b.ID}
}

// CreatePrivacyBlocklistsRequest encapsulates the request for creating a privacy blocklist.
type CreatePrivacyBlocklistsRequest struct {
	ProfileID         string
	PrivacyBlocklists []*PrivacyBlocklist
}

// ListPrivacyBlocklistsRequest encapsulates the request for getting the privacy blocklist.
type ListPrivacyBlocklistsRequest struct {
	ProfileID string
}

// AddPrivacyBlocklistsRequest encapsulates the request for adding a single privacy blocklist entry.
type AddPrivacyBlocklistsRequest struct {
	ProfileID string `json:"-"`
	ID        string `json:"id"`
	Active    *bool  `json:"active,omitempty"`
}

// UpdatePrivacyBlocklistsRequest encapsulates the request for updating a privacy blocklist.
type UpdatePrivacyBlocklistsRequest struct {
	ProfileID   string
	BlocklistID string
	Active      *bool `json:"active,omitempty"`
}

// DeletePrivacyBlocklistsRequest encapsulates the request for deleting a privacy blocklist.
type DeletePrivacyBlocklistsRequest struct {
	ProfileID   string
	BlocklistID string
}

// privacyBlocklistsResponse represents the NextDNS privacy blocklist service.
type privacyBlocklistsResponse struct {
	PrivacyBlocklists []*PrivacyBlocklist `json:"data"`
}

// PrivacyBlocklistsService communicates with the NextDNS privacy blocklist API endpoint.
type PrivacyBlocklistsService struct {
	client *Client
}

// Create creates a privacy blocklist list for a profile.
func (s *PrivacyBlocklistsService) Create(ctx context.Context, request *CreatePrivacyBlocklistsRequest) error {
	if request == nil {
		return fmt.Errorf("create privacy blocklists: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyBlocklistsAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPut, path, nil, writeForms(request.PrivacyBlocklists, (*PrivacyBlocklist).forWrite))
	if err != nil {
		return fmt.Errorf("create privacy blocklists: %w", err)
	}

	err = s.client.do(ctx, req, &privacyBlocklistsResponse{})
	if err != nil {
		return fmt.Errorf("create privacy blocklists: %w", err)
	}

	return nil
}

// List returns the privacy blocklist for a profile.
func (s *PrivacyBlocklistsService) List(ctx context.Context, request *ListPrivacyBlocklistsRequest) ([]*PrivacyBlocklist, error) {
	if request == nil {
		return nil, fmt.Errorf("list privacy blocklists: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyBlocklistsAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("list privacy blocklists: %w", err)
	}

	var response privacyBlocklistsResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("list privacy blocklists: %w", err)
	}

	return response.PrivacyBlocklists, nil
}

// Add adds a single blocklist to the privacy settings.
func (s *PrivacyBlocklistsService) Add(ctx context.Context, request *AddPrivacyBlocklistsRequest) error {
	if request == nil {
		return fmt.Errorf("add privacy blocklists: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyBlocklistsAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPost, path, nil, request)
	if err != nil {
		return fmt.Errorf("add privacy blocklists: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("add privacy blocklists: %w", err)
	}

	return nil
}

// Update modifies a single blocklist entry.
func (s *PrivacyBlocklistsService) Update(ctx context.Context, request *UpdatePrivacyBlocklistsRequest) error {
	if request == nil {
		return fmt.Errorf("update privacy blocklists: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyBlocklistsIDAPIPath(request.BlocklistID))
	body := struct {
		Active *bool `json:"active,omitempty"`
	}{
		Active: request.Active,
	}
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, body)
	if err != nil {
		return fmt.Errorf("update privacy blocklists: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update privacy blocklists: %w", err)
	}

	return nil
}

// Delete removes a single blocklist from the privacy settings.
func (s *PrivacyBlocklistsService) Delete(ctx context.Context, request *DeletePrivacyBlocklistsRequest) error {
	if request == nil {
		return fmt.Errorf("delete privacy blocklists: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyBlocklistsIDAPIPath(request.BlocklistID))
	req, err := s.client.newRequest(ctx, http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("delete privacy blocklists: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("delete privacy blocklists: %w", err)
	}

	return nil
}
