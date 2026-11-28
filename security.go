package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// securityAPIPath is the HTTP path for the security API.
const securityAPIPath = "security"

// Security represents the security settings of a profile.
type Security struct {
	ThreatIntelligenceFeeds bool `json:"threatIntelligenceFeeds"`
	AiThreatDetection       bool `json:"aiThreatDetection"`
	GoogleSafeBrowsing      bool `json:"googleSafeBrowsing"`
	Cryptojacking           bool `json:"cryptojacking"`
	DNSRebinding            bool `json:"dnsRebinding"`
	// Deprecated: now part of AiThreatDetection; the API always returns
	// false and ignores the value on writes.
	IdnHomographs bool `json:"idnHomographs"`
	// Deprecated: now part of AiThreatDetection; the API always returns
	// false and ignores the value on writes.
	Typosquatting bool `json:"typosquatting"`
	// Deprecated: the API always returns false and ignores the value on
	// writes.
	Dga     bool `json:"dga"`
	Nrd     bool `json:"nrd"`
	DDNS    bool `json:"ddns"`
	Parking bool `json:"parking"`
	// Deprecated: use Settings.Csam; this legacy alias reads and writes the
	// same value. It is a plain bool, so every Security.Update, and every
	// profile Create or Update that includes Security, sends it: set it to
	// the CSAM state you want, or the write switches CSAM blocking off. A
	// request that also sends Settings.Csam with a different value gets 400
	// conflictingCsamValues.
	Csam bool `json:"csam"`
	// Deprecated: manual TLD blocking is deprecated and its catalog frozen;
	// block a TLD with a Denylist entry instead. The API lists here the
	// active denylist entries that are in the TLD catalog, and returns 400
	// conflictingTldValues if a profile PATCH sends tlds and a denylist
	// that disagree.
	Tlds []*SecurityTlds `json:"tlds,omitempty"`

	// The protections below are pointers so an Update that leaves them nil
	// does not send false and switch them off. Only HighRiskTlds is in the
	// API docs; the API returns the others too.

	HighRiskTlds                    *bool `json:"highRiskTlds,omitempty"`
	NewlyActiveDomains              *bool `json:"newlyActiveDomains,omitempty"`
	AlgorithmicallyGeneratedDomains *bool `json:"algorithmicallyGeneratedDomains,omitempty"`
	FreeHostingDomains              *bool `json:"freeHostingDomains,omitempty"`
	TunnelingEndpoints              *bool `json:"tunnelingEndpoints,omitempty"`
	DataDropServices                *bool `json:"dataDropServices,omitempty"`
	ResidentialHosting              *bool `json:"residentialHosting,omitempty"`
	UntrustedCertificates           *bool `json:"untrustedCertificates,omitempty"`
	FastFluxNetworks                *bool `json:"fastFluxNetworks,omitempty"`
	DNSDataExfiltration             *bool `json:"dnsDataExfiltration,omitempty"`
	DNSPayloadDelivery              *bool `json:"dnsPayloadDelivery,omitempty"`
	DecentralizedWebGateways        *bool `json:"decentralizedWebGateways,omitempty"`
}

// UpdateSecurityRequest encapsulates the request for updating security settings.
type UpdateSecurityRequest struct {
	ProfileID string
	Security  *Security
}

// GetSecurityRequest encapsulates the request for getting a security settings.
type GetSecurityRequest struct {
	ProfileID string
}

// SecurityService is an interface for communicating with the NextDNS security API endpoint.
type SecurityService interface {
	Get(context.Context, *GetSecurityRequest) (*Security, error)
	Update(context.Context, *UpdateSecurityRequest) error
}

// securityResponse represents the security settings response.
type securityResponse struct {
	Security *Security `json:"data"`
}

// securityService represents the NextDNS security service.
type securityService struct {
	client *Client
}

var _ SecurityService = &securityService{}

// NewSecurityService returns a new NextDNS security service.
func NewSecurityService(client *Client) SecurityService {
	return &securityService{
		client: client,
	}
}

// Get returns the security settings of a profile.
func (s *securityService) Get(ctx context.Context, request *GetSecurityRequest) (*Security, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityAPIPath)
	req, err := s.client.newRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get the security settings: %w", err)
	}

	response := securityResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making a request to get the security settings: %w", err)
	}

	return response.Security, nil
}

// Update updates the security settings of a profile.
func (s *securityService) Update(ctx context.Context, request *UpdateSecurityRequest) error {
	if request == nil {
		return errNilRequest
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityAPIPath)
	req, err := s.client.newRequest(http.MethodPatch, path, nil, request.Security)
	if err != nil {
		return fmt.Errorf("error creating request to update the security settings: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("error making a request to update the security settings: %w", err)
	}

	return nil
}
