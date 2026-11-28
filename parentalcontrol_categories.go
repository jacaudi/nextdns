//nolint:dupl // ParentalControlCategoryEntry and ParentalControlServiceEntry are separate API resources with the same shape; a shared generic is out of scope
package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// parentalControlCategoriesAPIPath is the HTTP path for the parental control categories API.
const parentalControlCategoriesAPIPath = "parentalControl/categories"

// ParentalControlCategoryEntry represents a parental control category of a profile.
type ParentalControlCategoryEntry struct {
	ID         string `json:"id,omitempty"`
	Active     bool   `json:"active"`
	Recreation bool   `json:"recreation"`
}

// CreateParentalControlCategoriesRequest encapsulates the request for creating a parental control categories list.
type CreateParentalControlCategoriesRequest struct {
	ProfileID                 string
	ParentalControlCategories []*ParentalControlCategoryEntry
}

// UpdateParentalControlCategoriesRequest encapsulates the request for updating a parental control categories list.
type UpdateParentalControlCategoriesRequest struct {
	ProfileID                 string
	ID                        string
	ParentalControlCategories *ParentalControlCategoryEntry
}

// ListParentalControlCategoriesRequest encapsulates the request for getting a parental control categories list.
type ListParentalControlCategoriesRequest struct {
	ProfileID string
}

// DeleteParentalControlCategoriesRequest encapsulates the request for deleting a parental control category entry.
type DeleteParentalControlCategoriesRequest struct {
	ProfileID string
	ID        string
}

// parentalControlCategoriesResponse represents the parental control categories response.
type parentalControlCategoriesResponse struct {
	ParentalControlCategories []*ParentalControlCategoryEntry `json:"data"`
}

// ParentalControlCategoriesService communicates with the NextDNS parental control categories API endpoint.
type ParentalControlCategoriesService struct {
	client *Client
}

// Create creates a parental control categories list.
func (s *ParentalControlCategoriesService) Create(ctx context.Context, request *CreateParentalControlCategoriesRequest) error {
	if request == nil {
		return fmt.Errorf("create parental control categories: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlCategoriesAPIPath)
	req, err := s.client.newRequest(http.MethodPut, path, nil, request.ParentalControlCategories)
	if err != nil {
		return fmt.Errorf("create parental control categories: %w", err)
	}

	response := parentalControlCategoriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return fmt.Errorf("create parental control categories: %w", err)
	}

	return nil
}

// List returns a parental control categories list.
func (s *ParentalControlCategoriesService) List(ctx context.Context, request *ListParentalControlCategoriesRequest) ([]*ParentalControlCategoryEntry, error) {
	if request == nil {
		return nil, fmt.Errorf("list parental control categories: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlCategoriesAPIPath)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("list parental control categories: %w", err)
	}

	response := parentalControlCategoriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("list parental control categories: %w", err)
	}

	return response.ParentalControlCategories, nil
}

// Update updates a parental control categories list.
func (s *ParentalControlCategoriesService) Update(ctx context.Context, request *UpdateParentalControlCategoriesRequest) error {
	if request == nil {
		return fmt.Errorf("update parental control categories: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlCategoriesIDAPIPath(request.ID))
	req, err := s.client.newRequest(http.MethodPatch, path, nil, request.ParentalControlCategories)
	if err != nil {
		return fmt.Errorf("update parental control categories: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update parental control categories: %w", err)
	}

	return nil
}

// Delete removes a single parental control category entry.
func (s *ParentalControlCategoriesService) Delete(ctx context.Context, request *DeleteParentalControlCategoriesRequest) error {
	if request == nil {
		return fmt.Errorf("delete parental control categories: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlCategoriesIDAPIPath(request.ID))
	req, err := s.client.newRequest(http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("delete parental control categories: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("delete parental control categories: %w", err)
	}

	return nil
}

// parentalControlCategoriesIDAPIPath returns the HTTP path for the parental control categories API.
func parentalControlCategoriesIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", parentalControlCategoriesAPIPath, escapeSegment(id))
}
