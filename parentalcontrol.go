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
	// Services replaces the whole list when sent; use ParentalControlServices to
	// change one entry. A nil slice is not sent; a non-nil empty slice is sent
	// as [] and clears the list.
	Services []*ParentalControlServiceEntry `json:"services,omitzero"`
	// Categories replaces the whole list when sent; use
	// ParentalControlCategories to change one entry. A nil slice is not sent; a
	// non-nil empty slice is sent as [] and clears the list.
	Categories []*ParentalControlCategoryEntry `json:"categories,omitzero"`
	// Recreation is the recreation schedule. An empty schedule (no day
	// interval and no Timezone, as a Get returns) is not sent: in a PATCH it
	// resets every service and category recreation flag, while flags re-sent
	// in Services and Categories are kept (live acceptance, 2026-11-29).
	Recreation            *ParentalControlRecreation `json:"recreation,omitempty"`
	SafeSearch            *bool                      `json:"safeSearch,omitempty"`
	YoutubeRestrictedMode *bool                      `json:"youtubeRestrictedMode,omitempty"`
	BlockBypass           *bool                      `json:"blockBypass,omitempty"`
}

// forWrite returns a copy of p without the read-only service fields or an
// empty recreation schedule.
func (p *ParentalControl) forWrite() *ParentalControl {
	if p == nil {
		return nil
	}
	w := *p
	w.Services = writeForms(p.Services, (*ParentalControlServiceEntry).forWrite)
	if r := p.Recreation; r != nil && r.Timezone == nil && (r.Times == nil || *r.Times == (ParentalControlRecreationTimes{})) {
		w.Recreation = nil // an empty schedule resets every service and category recreation flag (live acceptance, 2026-11-29)
	}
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
	var response parentalControlResponse
	if err := s.client.call(ctx, "get parental control", apiRequest{method: http.MethodGet, path: path}, &response); err != nil {
		return nil, err
	}

	return response.ParentalControl, nil
}

// Update updates the parental control settings of a profile.
func (s *ParentalControlService) Update(ctx context.Context, request *UpdateParentalControlRequest) error {
	if request == nil {
		return fmt.Errorf("update parental control: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), parentalControlAPIPath)
	return s.client.call(ctx, "update parental control", apiRequest{method: http.MethodPatch, path: path, body: request.ParentalControl.forWrite()}, nil)
}
