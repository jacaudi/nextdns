package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// parentalControlServicesAPIPath is the HTTP path for the parental control services API.
const parentalControlServicesAPIPath = "parentalControl/services"

// ParentalControlServiceEntry represents a parental control service of a profile.
type ParentalControlServiceEntry struct {
	ID         string `json:"id,omitempty"`
	Active     *bool  `json:"active,omitempty"`
	Recreation *bool  `json:"recreation,omitempty"`
	// Website is read-only and never sent.
	Website *string `json:"website,omitempty"`
}

// forWrite returns a copy of e without Website.
func (e *ParentalControlServiceEntry) forWrite() *ParentalControlServiceEntry {
	if e == nil {
		return nil
	}
	w := *e
	w.Website = nil
	return &w
}

// CreateParentalControlServicesRequest encapsulates the request for creating a parental control services list.
type CreateParentalControlServicesRequest struct {
	ProfileID               string
	ParentalControlServices []*ParentalControlServiceEntry
}

// UpdateParentalControlServicesRequest encapsulates the request for updating a parental control services list.
type UpdateParentalControlServicesRequest struct {
	ProfileID               string
	ID                      string
	ParentalControlServices *ParentalControlServiceEntry
}

// ListParentalControlServicesRequest encapsulates the request for getting a parental control services list.
type ListParentalControlServicesRequest struct {
	ProfileID string
}

// DeleteParentalControlServicesRequest encapsulates the request for deleting a parental control service entry.
type DeleteParentalControlServicesRequest struct {
	ProfileID string
	ID        string
}

// parentalControlServicesResponse represents the NextDNS parental control services service.
type parentalControlServicesResponse struct {
	ParentalControlServices []*ParentalControlServiceEntry `json:"data"`
}

// ParentalControlServicesService communicates with the NextDNS parental control services API endpoint.
type ParentalControlServicesService struct {
	client *Client
}

// Create creates a parental control services list.
func (s *ParentalControlServicesService) Create(ctx context.Context, request *CreateParentalControlServicesRequest) error {
	if request == nil {
		return fmt.Errorf("create parental control services: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlServicesAPIPath)
	req, err := s.client.newRequest(http.MethodPut, path, nil, writeForms(request.ParentalControlServices, (*ParentalControlServiceEntry).forWrite))
	if err != nil {
		return fmt.Errorf("create parental control services: %w", err)
	}

	response := parentalControlServicesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return fmt.Errorf("create parental control services: %w", err)
	}

	return nil
}

// List returns a parental control services list.
func (s *ParentalControlServicesService) List(ctx context.Context, request *ListParentalControlServicesRequest) ([]*ParentalControlServiceEntry, error) {
	if request == nil {
		return nil, fmt.Errorf("list parental control services: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlServicesAPIPath)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("list parental control services: %w", err)
	}

	response := parentalControlServicesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("list parental control services: %w", err)
	}

	return response.ParentalControlServices, nil
}

// Update updates a parental control services list.
func (s *ParentalControlServicesService) Update(ctx context.Context, request *UpdateParentalControlServicesRequest) error {
	if request == nil {
		return fmt.Errorf("update parental control services: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlServicesIDAPIPath(request.ID))
	body := request.ParentalControlServices.forWrite()
	if body != nil {
		body.ID = "" // the path carries it
	}
	req, err := s.client.newRequest(http.MethodPatch, path, nil, body)
	if err != nil {
		return fmt.Errorf("update parental control services: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update parental control services: %w", err)
	}

	return nil
}

// Delete removes a single parental control service entry.
func (s *ParentalControlServicesService) Delete(ctx context.Context, request *DeleteParentalControlServicesRequest) error {
	if request == nil {
		return fmt.Errorf("delete parental control services: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlServicesIDAPIPath(request.ID))
	req, err := s.client.newRequest(http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("delete parental control services: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("delete parental control services: %w", err)
	}

	return nil
}

// parentalControlServicesIDAPIPath returns the HTTP path for the parental control services API.
func parentalControlServicesIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", parentalControlServicesAPIPath, escapeSegment(id))
}
