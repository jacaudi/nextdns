package nextdns

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// profilesService is the HTTP path for the profiles API.
const profilesAPIPath = "profiles"

// CreateProfileRequest encapsulates the request for creating a new profile.
type CreateProfileRequest struct {
	Name            string           `json:"name,omitempty"`
	Security        *Security        `json:"security,omitempty"`
	Privacy         *Privacy         `json:"privacy,omitempty"`
	ParentalControl *ParentalControl `json:"parentalControl,omitempty"`
	Denylist        []*Denylist      `json:"denylist,omitempty"`
	Allowlist       []*Allowlist     `json:"allowlist,omitempty"`
	Settings        *Settings        `json:"settings,omitempty"`
	Rewrites        []*Rewrites      `json:"rewrites,omitempty"`
}

// UpdateProfileRequest encapsulates the request for setting custom profile settings.
type UpdateProfileRequest struct {
	ProfileID string
	Profile   *Profile
}

// MarshalJSON ensures Profile.ID (populated by Get) does not leak into the
// PATCH body. The HTTP path already carries the profile id via ProfileID;
// including it again in the body widens the API contract in a way the v0
// SDK never produced.
func (r *UpdateProfileRequest) MarshalJSON() ([]byte, error) {
	if r.Profile == nil {
		return []byte("null"), nil
	}
	clone := *r.Profile
	clone.ID = ""
	// type alias to avoid recursive MarshalJSON (Profile has no custom one,
	// but the alias trick is the idiomatic guard).
	type profileAlias Profile
	return json.Marshal((*profileAlias)(&clone))
}

// GetProfileRequest encapsulates the request for getting a profile.
type GetProfileRequest struct {
	ProfileID string
}

// ListProfileRequest encapsulates the request for listing all the profiles.
type ListProfileRequest struct {
	// Deprecated: /profiles is not paginated; List returns every profile in
	// one response, and the API rejects ?limit= with 400 extraneous.
	Cursor string
}

// DeleteProfileRequest encapsulates the request for deleting a profile.
type DeleteProfileRequest struct {
	ProfileID string
}

// ProfilesService is an interface for communicating with the NextDNS API.
type ProfilesService interface {
	Create(context.Context, *CreateProfileRequest) (string, error)
	Get(context.Context, *GetProfileRequest) (*Profile, error)
	Update(context.Context, *UpdateProfileRequest) error
	List(context.Context, *ListProfileRequest) (*ListProfilesResponse, error)
	Delete(context.Context, *DeleteProfileRequest) error
}

// Profile represents a NextDNS profile.
type Profile struct {
	ID              string           `json:"id,omitempty"`
	Name            string           `json:"name,omitempty"`
	Fingerprint     string           `json:"fingerprint,omitempty"`
	Security        *Security        `json:"security,omitempty"`
	Privacy         *Privacy         `json:"privacy,omitempty"`
	ParentalControl *ParentalControl `json:"parentalControl,omitempty"`
	Denylist        []*Denylist      `json:"denylist,omitempty"`
	Allowlist       []*Allowlist     `json:"allowlist,omitempty"`
	Settings        *Settings        `json:"settings,omitempty"`
	Rewrites        []*Rewrites      `json:"rewrites,omitempty"`
	Setup           *Setup           `json:"setup,omitempty"`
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
	Metadata struct {
		Pagination struct {
			Cursor string `json:"cursor"`
		} `json:"pagination"`
	} `json:"meta,omitempty"`
}

// ListProfilesResponse represents the response from listing profiles with pagination info.
type ListProfilesResponse struct {
	Profiles []*ProfileSummary
	// Deprecated: /profiles is not paginated, so Cursor is always empty.
	Cursor string
}

// profilesService represents the NextDNS profiles service.
type profilesService struct {
	client *Client
}

var _ ProfilesService = &profilesService{}

// NewProfilesService returns a new NextDNS profiles service.
func NewProfilesService(client *Client) ProfilesService {
	return &profilesService{
		client: client,
	}
}

// List returns a list of profiles with pagination support.
func (s *profilesService) List(ctx context.Context, request *ListProfileRequest) (*ListProfilesResponse, error) {
	var req *http.Request
	var err error

	if request != nil && request.Cursor != "" {
		query := url.Values{}
		query.Set("cursor", request.Cursor)
		req, err = s.client.newRequest(http.MethodGet, profilesAPIPath, query, nil)
	} else {
		req, err = s.client.newRequest(http.MethodGet, profilesAPIPath, nil, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("error creating request to list the profiles: %w", err)
	}

	response := profilesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making a request to list the profiles: %w", err)
	}

	return &ListProfilesResponse{
		Profiles: response.Profiles,
		Cursor:   response.Metadata.Pagination.Cursor,
	}, nil
}

// Create creates a profile and returns a profile ID.
func (s *profilesService) Create(ctx context.Context, request *CreateProfileRequest) (string, error) {
	if request == nil {
		return "", errNilRequest
	}
	req, err := s.client.newRequest(http.MethodPost, profilesAPIPath, nil, request)
	if err != nil {
		return "", fmt.Errorf("error creating request to create a profile: %w", err)
	}

	response := &newProfileResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return "", fmt.Errorf("error making a request to create a profile: %w", err)
	}

	return response.Profile.ID, nil
}

// Update updates the settings of a profile.
func (s *profilesService) Update(ctx context.Context, request *UpdateProfileRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := profileAPIPath(request.ProfileID)
	req, err := s.client.newRequest(http.MethodPatch, path, nil, request)
	if err != nil {
		return fmt.Errorf("error creating request to update the profile: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making a request to update the profile: %w", err)
	}

	return nil
}

// Get returns a profile.
func (s *profilesService) Get(ctx context.Context, request *GetProfileRequest) (*Profile, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := profileAPIPath(request.ProfileID)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get the profile: %w", err)
	}

	response := profileResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making a request to get the profile: %w", err)
	}

	return response.Profile, nil
}

// Delete deletes a profile.
func (s *profilesService) Delete(ctx context.Context, request *DeleteProfileRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := profileAPIPath(request.ProfileID)
	req, err := s.client.newRequest(http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("error creating request to delete the profile: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making a request to delete the profile: %w", err)
	}

	return nil
}

// profileAPIPath returns the profile API path.
func profileAPIPath(profile string) string {
	return fmt.Sprintf("%s/%s", profilesAPIPath, escapeSegment(profile))
}
