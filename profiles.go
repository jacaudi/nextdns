package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// profilesAPIPath is the HTTP path for the profiles API.
const profilesAPIPath = "profiles"

// CreateProfileRequest encapsulates the request for creating a new profile.
// A nil field is not sent, so the server applies its default.
type CreateProfileRequest struct {
	Name            *string          `json:"name,omitempty"`
	Security        *Security        `json:"security,omitempty"`
	Privacy         *Privacy         `json:"privacy,omitempty"`
	ParentalControl *ParentalControl `json:"parentalControl,omitempty"`
	// Denylist replaces the whole list when sent. A nil or empty slice is not
	// sent, so it cannot clear the list; remove entries through Client.Denylist.
	Denylist []*DenylistEntry `json:"denylist,omitempty"`
	// Allowlist replaces the whole list when sent. A nil or empty slice is not
	// sent, so it cannot clear the list; remove entries through Client.Allowlist.
	Allowlist []*AllowlistEntry `json:"allowlist,omitempty"`
	Settings  *Settings         `json:"settings,omitempty"`
	// Rewrites replaces the whole list when sent. A nil or empty slice is not
	// sent, so it cannot clear the list; remove entries through Client.Rewrites.
	Rewrites []*Rewrite `json:"rewrites,omitempty"`
}

// forWrite returns a copy of r without the read-only nested fields.
func (r *CreateProfileRequest) forWrite() *CreateProfileRequest {
	if r == nil {
		return nil
	}
	w := *r
	w.Privacy = r.Privacy.forWrite()
	w.ParentalControl = r.ParentalControl.forWrite()
	w.Rewrites = writeForms(r.Rewrites, (*Rewrite).forWrite)
	return &w
}

// UpdateProfileRequest encapsulates the request for setting custom profile settings.
type UpdateProfileRequest struct {
	ProfileID string
	Profile   *Profile
}

// GetProfileRequest encapsulates the request for getting a profile.
type GetProfileRequest struct {
	ProfileID string
}

// ListProfileRequest encapsulates the request for listing all the profiles.
// /profiles is not paginated, so it has no fields.
type ListProfileRequest struct{}

// DeleteProfileRequest encapsulates the request for deleting a profile.
type DeleteProfileRequest struct {
	ProfileID string
}

// Profile represents a NextDNS profile. A nil field is not sent, so Update
// keeps the server's value; the read-only ID, Fingerprint and Setup are
// never sent.
type Profile struct {
	ID              string           `json:"id,omitempty"`
	Name            *string          `json:"name,omitempty"`
	Fingerprint     string           `json:"fingerprint,omitempty"`
	Security        *Security        `json:"security,omitempty"`
	Privacy         *Privacy         `json:"privacy,omitempty"`
	ParentalControl *ParentalControl `json:"parentalControl,omitempty"`
	// Denylist replaces the whole list when sent; use Client.Denylist to
	// change one entry. A nil or empty slice is not
	// sent, so it cannot clear the list; remove entries through Client.Denylist.
	Denylist []*DenylistEntry `json:"denylist,omitempty"`
	// Allowlist replaces the whole list when sent; use Client.Allowlist to
	// change one entry. A nil or empty slice is not
	// sent, so it cannot clear the list; remove entries through Client.Allowlist.
	Allowlist []*AllowlistEntry `json:"allowlist,omitempty"`
	Settings  *Settings         `json:"settings,omitempty"`
	// Rewrites replaces the whole list when sent; use Client.Rewrites to add
	// or delete one. A nil or empty slice is not
	// sent, so it cannot clear the list; remove entries through Client.Rewrites.
	Rewrites []*Rewrite `json:"rewrites,omitempty"`
	Setup    *Setup     `json:"setup,omitempty"`
}

// forWrite returns a copy of p without the read-only fields.
func (p *Profile) forWrite() *Profile {
	if p == nil {
		return nil
	}
	w := *p
	w.ID = ""
	w.Fingerprint = ""
	w.Setup = nil
	w.Privacy = p.Privacy.forWrite()
	w.ParentalControl = p.ParentalControl.forWrite()
	w.Rewrites = writeForms(p.Rewrites, (*Rewrite).forWrite)
	return &w
}

// newProfileRequest represents the response from a new profile request.
type newProfileResponse struct {
	Profile struct {
		ID string `json:"id"`
	} `json:"data"`
}

// ProfileSummary is one entry in a list-profiles response.
//
// Use Profile (with full details) for single-profile Get / Update calls.
type ProfileSummary struct {
	ID          string      `json:"id"`
	Fingerprint string      `json:"fingerprint"`
	Name        string      `json:"name"`
	Role        ProfileRole `json:"role"` // the caller's role on the profile
}

// profileResponse represents the response for the profile from the NextDNS API.
type profileResponse struct {
	Profile *Profile `json:"data"`
}

// profilesResponse represents the response for listing the profiles from the NextDNS API.
type profilesResponse struct {
	Profiles []*ProfileSummary `json:"data"`
}

// ListProfilesResponse represents the response from listing profiles.
type ListProfilesResponse struct {
	Profiles []*ProfileSummary
}

// ProfilesService communicates with the NextDNS API.
type ProfilesService struct {
	client *Client
}

// List returns every profile the API key can access.
func (s *ProfilesService) List(ctx context.Context, _ *ListProfileRequest) (*ListProfilesResponse, error) {
	var response profilesResponse
	if err := s.client.call(ctx, "list profiles", apiRequest{method: http.MethodGet, path: profilesAPIPath}, &response); err != nil {
		return nil, err
	}

	return &ListProfilesResponse{Profiles: response.Profiles}, nil
}

// Create creates a profile and returns a profile ID.
func (s *ProfilesService) Create(ctx context.Context, request *CreateProfileRequest) (string, error) {
	if request == nil {
		return "", fmt.Errorf("create profile: %w", errNilRequest)
	}
	var response newProfileResponse
	if err := s.client.call(ctx, "create profile", apiRequest{method: http.MethodPost, path: profilesAPIPath, body: request.forWrite()}, &response); err != nil {
		return "", err
	}
	if response.Profile.ID == "" { // a success response must carry the created profile's ID
		return "", fmt.Errorf("create profile: %w", &Error{Type: ErrorTypeMalformed, Message: errMalformedError})
	}

	return response.Profile.ID, nil
}

// Update updates the settings of a profile.
func (s *ProfilesService) Update(ctx context.Context, request *UpdateProfileRequest) error {
	if request == nil {
		return fmt.Errorf("update profile: %w", errNilRequest)
	}
	path := profileAPIPath(request.ProfileID)
	return s.client.call(ctx, "update profile", apiRequest{method: http.MethodPatch, path: path, body: request.Profile.forWrite()}, nil)
}

// Get returns a profile.
func (s *ProfilesService) Get(ctx context.Context, request *GetProfileRequest) (*Profile, error) {
	if request == nil {
		return nil, fmt.Errorf("get profile: %w", errNilRequest)
	}
	path := profileAPIPath(request.ProfileID)
	var response profileResponse
	if err := s.client.call(ctx, "get profile", apiRequest{method: http.MethodGet, path: path, redactResponse: true}, &response); err != nil {
		return nil, err
	}

	return response.Profile, nil
}

// Delete deletes a profile.
func (s *ProfilesService) Delete(ctx context.Context, request *DeleteProfileRequest) error {
	if request == nil {
		return fmt.Errorf("delete profile: %w", errNilRequest)
	}
	path := profileAPIPath(request.ProfileID)
	return s.client.call(ctx, "delete profile", apiRequest{method: http.MethodDelete, path: path}, nil)
}

// profileAPIPath returns the profile API path.
func profileAPIPath(profile string) string {
	return fmt.Sprintf("%s/%s", profilesAPIPath, escapeSegment(profile))
}
