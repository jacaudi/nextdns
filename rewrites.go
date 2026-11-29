package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// rewritesAPIPath is the HTTP path for the rewrites API.
const rewritesAPIPath = "rewrites"

// Rewrite is one DNS rewrite of a profile.
type Rewrite struct {
	// ID is server-assigned and read-only.
	ID      string  `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	Type    string  `json:"type,omitempty"` // read-only
	Content *string `json:"content,omitempty"`
}

// forWrite returns a copy of r holding only the writable fields.
func (r *Rewrite) forWrite() *Rewrite {
	if r == nil {
		return nil
	}
	return &Rewrite{Name: r.Name, Content: r.Content}
}

// CreateRewritesRequest encapsulates the request for creating a new rewrite.
type CreateRewritesRequest struct {
	ProfileID string
	Rewrites  *Rewrite
}

// ListRewritesRequest encapsulates the request for getting an rewrites.
type ListRewritesRequest struct {
	ProfileID string
}

// DeleteRewritesRequest encapsulates the request for deleting a rewrite.
type DeleteRewritesRequest struct {
	ProfileID string
	ID        string
}

// rewritesResponse represents the rewrites response.
type rewritesResponse struct {
	Rewrites []*Rewrite `json:"data"`
}

// createRewritesResponse represents the response when creating a rewrite from the NextDNS API.
type createRewritesResponse struct {
	Rewrites *Rewrite `json:"data"`
}

// RewritesService communicates with the NextDNS rewrites API endpoint.
type RewritesService struct {
	client *Client
}

// Create creates a rewrite and returns its ID.
func (s *RewritesService) Create(ctx context.Context, request *CreateRewritesRequest) (string, error) {
	if request == nil {
		return "", fmt.Errorf("create rewrites: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), rewritesAPIPath)

	var response createRewritesResponse
	if err := s.client.call(ctx, "create rewrites", apiRequest{method: http.MethodPost, path: path, body: request.Rewrites.forWrite()}, &response); err != nil {
		return "", err
	}
	if response.Rewrites == nil { // a success response must carry the created rewrite
		return "", fmt.Errorf("create rewrites: %w", &Error{Type: ErrorTypeMalformed, Message: errMalformedError})
	}

	return response.Rewrites.ID, nil
}

// List returns the rewrites of a profile.
func (s *RewritesService) List(ctx context.Context, request *ListRewritesRequest) ([]*Rewrite, error) {
	if request == nil {
		return nil, fmt.Errorf("list rewrites: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), rewritesAPIPath)
	var response rewritesResponse
	if err := s.client.call(ctx, "list rewrites", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
	}

	return response.Rewrites, nil
}

// Delete deletes a rewrite.
func (s *RewritesService) Delete(ctx context.Context, request *DeleteRewritesRequest) error {
	if request == nil {
		return fmt.Errorf("delete rewrites: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), rewritesIDAPIPath(request.ID))
	return s.client.call(ctx, "delete rewrites", apiRequest{method: http.MethodDelete, path: path}, nil)
}

// rewritesIDAPIPath returns the HTTP path for the rewrites API.
func rewritesIDAPIPath(id string) string {
	return fmt.Sprintf("%s/%s", rewritesAPIPath, escapeSegment(id))
}
