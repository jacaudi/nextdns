package nextdns

import (
	"context"
	"fmt"
	"net/http"
)

// securityAPIPath is the HTTP path for the security API.
const securityAPIPath = "security"

// Security represents the security settings of a profile. A nil field is
// not sent, so Update keeps the server's value.
type Security struct {
	ThreatIntelligenceFeeds         *bool `json:"threatIntelligenceFeeds,omitempty"`
	AIThreatDetection               *bool `json:"aiThreatDetection,omitempty"`
	GoogleSafeBrowsing              *bool `json:"googleSafeBrowsing,omitempty"`
	Cryptojacking                   *bool `json:"cryptojacking,omitempty"`
	DNSRebinding                    *bool `json:"dnsRebinding,omitempty"`
	NRD                             *bool `json:"nrd,omitempty"`
	DDNS                            *bool `json:"ddns,omitempty"`
	Parking                         *bool `json:"parking,omitempty"`
	HighRiskTLDs                    *bool `json:"highRiskTlds,omitempty"`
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

// securityResponse represents the security settings response.
type securityResponse struct {
	Security *Security `json:"data"`
}

// SecurityService communicates with the NextDNS security API endpoint.
type SecurityService struct {
	client *Client
}

// Get returns the security settings of a profile.
func (s *SecurityService) Get(ctx context.Context, request *GetSecurityRequest) (*Security, error) {
	if request == nil {
		return nil, fmt.Errorf("get security: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get security: %w", err)
	}

	var response securityResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get security: %w", err)
	}

	return response.Security, nil
}

// Update updates the security settings of a profile.
func (s *SecurityService) Update(ctx context.Context, request *UpdateSecurityRequest) error {
	if request == nil {
		return fmt.Errorf("update security: %w", errNilRequest)
	}
	path := fmt.Sprintf("%s/%s", profileAPIPath(request.ProfileID), securityAPIPath)
	req, err := s.client.newRequest(ctx, http.MethodPatch, path, nil, request.Security)
	if err != nil {
		return fmt.Errorf("update security: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("update security: %w", err)
	}

	return nil
}
