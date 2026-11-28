//nolint:dupl // PrivacyNatives and SecurityTlds are separate API resources with the same shape; a shared generic is out of scope
package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// privacyNativesAPIPath is the HTTP path for the privacy native tracking protection API.
const privacyNativesAPIPath = "privacy/natives"

// privacyNativesIDAPIPath returns the HTTP path for a specific privacy native.
func privacyNativesIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", privacyNativesAPIPath, escapeSegment(id))
}

// PrivacyNatives represents a privacy native tracking protection of a profile.
type PrivacyNatives struct {
	ID string `json:"id"`
}

// CreatePrivacyNativesRequest encapsulates the request for creating a privacy native tracking protection list.
type CreatePrivacyNativesRequest struct {
	ProfileID      string
	PrivacyNatives []*PrivacyNatives
}

// ListPrivacyNativesRequest encapsulates the request for getting the privacy native tracking protection list.
type ListPrivacyNativesRequest struct {
	ProfileID string
}

// AddPrivacyNativesRequest encapsulates the request for adding a single privacy native entry.
type AddPrivacyNativesRequest struct {
	ProfileID string `json:"-"`
	ID        string `json:"id"`
	Active    *bool  `json:"active,omitempty"`
}

// UpdatePrivacyNativesRequest encapsulates the request for updating a privacy native.
type UpdatePrivacyNativesRequest struct {
	ProfileID string
	NativeID  string
	Active    *bool `json:"active,omitempty"`
}

// DeletePrivacyNativesRequest encapsulates the request for deleting a privacy native.
type DeletePrivacyNativesRequest struct {
	ProfileID string
	NativeID  string
}

// privacyNativesResponse represents the NextDNS privacy native tracking protection service.
type privacyNativesResponse struct {
	PrivacyNatives []*PrivacyNatives `json:"data"`
}

// PrivacyNativesService communicates with the NextDNS privacy native tracking protection API endpoint.
type PrivacyNativesService struct {
	client *Client
}

// Create creates a privacy native tracking protection list.
func (s *PrivacyNativesService) Create(ctx context.Context, request *CreatePrivacyNativesRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyNativesAPIPath)
	req, err := s.client.newRequest(http.MethodPut, path, nil, request.PrivacyNatives)
	if err != nil {
		return fmt.Errorf("error creating request to create a privacy native list: %w", err)
	}

	response := privacyNativesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return fmt.Errorf("error making a request to create a privacy native list: %w", err)
	}

	return nil
}

// List returns the privacy native tracking protection list.
func (s *PrivacyNativesService) List(ctx context.Context, request *ListPrivacyNativesRequest) ([]*PrivacyNatives, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyNativesAPIPath)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to list the privacy native list: %w", err)
	}

	response := privacyNativesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making a request to list the privacy native list: %w", err)
	}

	return response.PrivacyNatives, nil
}

// Add adds a single native tracking protection.
func (s *PrivacyNativesService) Add(ctx context.Context, request *AddPrivacyNativesRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyNativesAPIPath)
	req, err := s.client.newRequest(http.MethodPost, path, nil, request)
	if err != nil {
		return fmt.Errorf("error creating request to add privacy native %s: %w", request.ID, err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making request to add privacy native %s: %w", request.ID, err)
	}

	return nil
}

// Update modifies a single native tracking protection entry.
func (s *PrivacyNativesService) Update(ctx context.Context, request *UpdatePrivacyNativesRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyNativesIDAPIPath(request.NativeID))
	body := struct {
		Active *bool `json:"active,omitempty"`
	}{
		Active: request.Active,
	}
	req, err := s.client.newRequest(http.MethodPatch, path, nil, body)
	if err != nil {
		return fmt.Errorf("error creating request to update privacy native %s: %w", request.NativeID, err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making request to update privacy native %s: %w", request.NativeID, err)
	}

	return nil
}

// Delete removes a single native tracking protection.
func (s *PrivacyNativesService) Delete(ctx context.Context, request *DeletePrivacyNativesRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), privacyNativesIDAPIPath(request.NativeID))
	req, err := s.client.newRequest(http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("error creating request to delete privacy native %s: %w", request.NativeID, err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making request to delete privacy native %s: %w", request.NativeID, err)
	}

	return nil
}
