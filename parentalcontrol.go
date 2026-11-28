package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// parentalControlAPIPath is the HTTP path for the parental control settings API.
const parentalControlAPIPath = "parentalControl"

// ParentalControlRecreationInterval represents the start and end time of a parental control recreation interval.
type ParentalControlRecreationInterval struct {
	Start *string `json:"start,omitempty"`
	End   *string `json:"end,omitempty"`
}

// ParentalControlRecreationTimes represents the days and times of the week when the parental control is active.
type ParentalControlRecreationTimes struct {
	Monday    *ParentalControlRecreationInterval `json:"monday,omitempty"`
	Tuesday   *ParentalControlRecreationInterval `json:"tuesday,omitempty"`
	Wednesday *ParentalControlRecreationInterval `json:"wednesday,omitempty"`
	Thursday  *ParentalControlRecreationInterval `json:"thursday,omitempty"`
	Friday    *ParentalControlRecreationInterval `json:"friday,omitempty"`
	Saturday  *ParentalControlRecreationInterval `json:"saturday,omitempty"`
	Sunday    *ParentalControlRecreationInterval `json:"sunday,omitempty"`
}

// ParentalControlRecreation represents the parental control recreation of a profile.
type ParentalControlRecreation struct {
	Times    *ParentalControlRecreationTimes `json:"times,omitempty"`
	Timezone *string                         `json:"timezone,omitempty"`
}

// ParentalControl represents the parental control settings of a profile. A
// nil field is not sent, so Update keeps the server's value.
type ParentalControl struct {
	// Services replaces the whole list when sent; use ParentalControlServices
	// to change one entry.
	Services []*ParentalControlServiceEntry `json:"services,omitempty"`
	// Categories replaces the whole list when sent; use
	// ParentalControlCategories to change one entry.
	Categories            []*ParentalControlCategoryEntry `json:"categories,omitempty"`
	Recreation            *ParentalControlRecreation      `json:"recreation,omitempty"`
	SafeSearch            *bool                           `json:"safeSearch,omitempty"`
	YoutubeRestrictedMode *bool                           `json:"youtubeRestrictedMode,omitempty"`
	BlockBypass           *bool                           `json:"blockBypass,omitempty"`
}

// forWrite returns a copy of p without the read-only service fields.
func (p *ParentalControl) forWrite() *ParentalControl {
	if p == nil {
		return nil
	}
	w := *p
	w.Services = writeForms(p.Services, (*ParentalControlServiceEntry).forWrite)
	return &w
}

// UpdateParentalControlRequest encapsulates the request for updating a parental control settings.
type UpdateParentalControlRequest struct {
	ProfileID       string
	ParentalControl *ParentalControl
}

// GetParentalControlRequest encapsulates the request for getting a parental control settings.
type GetParentalControlRequest struct {
	ProfileID string
}

// parentalControlResponse represents the NextDNS parental control service.
type parentalControlResponse struct {
	ParentalControl *ParentalControl `json:"data"`
}

// ParentalControlService communicates with the NextDNS parental control API endpoint.
type ParentalControlService struct {
	client *Client
}

// Get returns the parental control settings of a profile.
func (s *ParentalControlService) Get(ctx context.Context, request *GetParentalControlRequest) (*ParentalControl, error) {
	if request == nil {
		return nil, fmt.Errorf("get parental control: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get parental control: %w", err)
	}

	var response parentalControlResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get parental control: %w", err)
	}

	return response.ParentalControl, nil
}

// Update updates the parental control settings of a profile.
func (s *ParentalControlService) Update(ctx context.Context, request *UpdateParentalControlRequest) error {
	if request == nil {
		return fmt.Errorf("update parental control: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.ParentalControl.forWrite())
	if err != nil {
		return fmt.Errorf("update parental control: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update parental control: %w", err)
	}

	return nil
}
