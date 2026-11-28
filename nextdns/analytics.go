package nextdns

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

const analyticsAPIPath = "analytics"

// AnalyticsOptions contains common parameters for all analytics endpoints.
type AnalyticsOptions struct {
	From   string // Date filter (ISO 8601, Unix timestamp, or relative like "-7d")
	To     string // Date filter
	Limit  int    // Results per page (1-500, default 10, per the API docs; SDK does not enforce)
	Cursor string // Pagination cursor
	Device string // Filter by device ID
}

// AnalyticsTimeSeriesOptions extends AnalyticsOptions with time series parameters.
type AnalyticsTimeSeriesOptions struct {
	AnalyticsOptions
	Interval  string // Window duration ("1h", "1d", or seconds)
	Alignment string // "start", "end", or "clock"
	Timezone  string // IANA timezone (e.g., "America/New_York")
	Partials  string // "none", "start", "end", "all"
}

// AnalyticsEntry represents a single item in analytics responses.
//
// ID holds the row's key. Most families send it under their own name, which
// the SDK copies into ID: status (status), domains (domain), queryTypes (the
// numeric DNS type, e.g. "28"), ips (ip), destinations (country code, or
// company for type=gafam). Reasons and devices send "id" directly.
type AnalyticsEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Queries int    `json:"queries"`

	// Root is the registrable domain of a domains row; the API omits it when
	// the domain is itself a root.
	Root string `json:"root,omitempty"`
	// Tracker names the tracker a domains row belongs to, when known.
	Tracker string `json:"tracker,omitempty"`
}

// AnalyticsTimeSeriesEntry has queries as an array for each time window.
// ID is filled as described on AnalyticsEntry.
type AnalyticsTimeSeriesEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Queries []int  `json:"queries"`
}

// analyticsRowKey holds the family-specific keys analytics rows send instead of "id".
type analyticsRowKey struct {
	Status  string          `json:"status"`
	Domain  string          `json:"domain"`
	Type    json.RawMessage `json:"type"` // an int for queryTypes; raw so no other shape can fail the decode
	IP      string          `json:"ip"`
	Code    string          `json:"code"`
	Company string          `json:"company"`
}

func (k analyticsRowKey) id() string {
	var typ string
	if json.Unmarshal(k.Type, &typ) != nil { // not a JSON string, so a number (or absent)
		typ = string(k.Type)
	}
	return cmp.Or(k.Status, k.Domain, typ, k.IP, k.Code, k.Company)
}

// analyticsRows and analyticsSeriesRows decode response rows and fill ID from
// each family's key. The decoding lives on these unexported types, not on
// AnalyticsEntry, so it never takes over a caller's struct that embeds an entry.
type (
	analyticsRows       []*AnalyticsEntry
	analyticsSeriesRows []*AnalyticsTimeSeriesEntry
)

// UnmarshalJSON implements json.Unmarshaler.
func (r *analyticsRows) UnmarshalJSON(b []byte) error {
	var rows []*struct {
		AnalyticsEntry
		analyticsRowKey
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return err
	}
	if rows == nil { // "data": null
		*r = nil
		return nil
	}
	*r = make(analyticsRows, len(rows))
	for i, row := range rows {
		if row != nil {
			row.ID = cmp.Or(row.ID, row.id())
			(*r)[i] = &row.AnalyticsEntry
		}
	}
	return nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (r *analyticsSeriesRows) UnmarshalJSON(b []byte) error {
	var rows []*struct {
		AnalyticsTimeSeriesEntry
		analyticsRowKey
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return err
	}
	if rows == nil { // "data": null
		*r = nil
		return nil
	}
	*r = make(analyticsSeriesRows, len(rows))
	for i, row := range rows {
		if row != nil {
			row.ID = cmp.Or(row.ID, row.id())
			(*r)[i] = &row.AnalyticsTimeSeriesEntry
		}
	}
	return nil
}

// AnalyticsPagination contains cursor for pagination.
type AnalyticsPagination struct {
	Cursor string `json:"cursor"`
}

// AnalyticsSeriesInfo contains time series metadata.
type AnalyticsSeriesInfo struct {
	Times    []string `json:"times"`
	Interval int      `json:"interval"`
}

// analyticsResponse is the internal response wrapper for standard analytics.
type analyticsResponse struct {
	Data analyticsRows `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
	} `json:"meta"`
}

// analyticsTimeSeriesResponse is the internal response wrapper for time series analytics.
type analyticsTimeSeriesResponse struct {
	Data analyticsSeriesRows `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
		Series     AnalyticsSeriesInfo `json:"series"`
	} `json:"meta"`
}

// Public response types returned to users

// AnalyticsResponse contains analytics data with pagination info.
type AnalyticsResponse struct {
	Data       []*AnalyticsEntry
	Pagination AnalyticsPagination
}

// AnalyticsTimeSeriesResponse contains time series analytics data.
type AnalyticsTimeSeriesResponse struct {
	Data       []*AnalyticsTimeSeriesEntry
	Pagination AnalyticsPagination
	Series     AnalyticsSeriesInfo
}

// Request types for analytics endpoints

// GetAnalyticsRequest is used for status and devices endpoints.
type GetAnalyticsRequest struct {
	ProfileID string
	Options   *AnalyticsOptions
}

// GetAnalyticsTimeSeriesRequest is used for status and devices time series.
type GetAnalyticsTimeSeriesRequest struct {
	ProfileID string
	Options   *AnalyticsTimeSeriesOptions
}

// GetAnalyticsDomainsRequest includes domain-specific filters.
type GetAnalyticsDomainsRequest struct {
	ProfileID string
	Options   *AnalyticsOptions
	Status    LogStatus // Filter: "default", "blocked", "allowed"
	Root      bool      // Aggregate by root domain
	// Reason filters by one reason ID from GetReasons, e.g.
	// "blocklist:nextdns-recommended" or "denylist". It does not imply a Status.
	Reason string
}

// GetAnalyticsDomainsTimeSeriesRequest includes domain-specific filters for time series.
//
// Deprecated: the API has no domains;series endpoint (it answers 404
// notFound), so GetDomainsSeries always fails. Use GetDomains.
type GetAnalyticsDomainsTimeSeriesRequest struct {
	ProfileID string
	Options   *AnalyticsTimeSeriesOptions
	Status    LogStatus
	Root      bool
}

// GetAnalyticsDestinationsRequest requires a type parameter.
type GetAnalyticsDestinationsRequest struct {
	ProfileID string
	Options   *AnalyticsOptions
	Type      DestinationType // Required: "countries" or "gafam"
}

// GetAnalyticsDestinationsTimeSeriesRequest requires a type parameter.
type GetAnalyticsDestinationsTimeSeriesRequest struct {
	ProfileID string
	Options   *AnalyticsTimeSeriesOptions
	Type      DestinationType
}

// AnalyticsService provides access to NextDNS analytics data.
type AnalyticsService interface {
	// Status returns query counts by resolution status (default, blocked, allowed).
	GetStatus(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error)
	GetStatusSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// Domains returns top queried domains.
	GetDomains(ctx context.Context, request *GetAnalyticsDomainsRequest) (*AnalyticsResponse, error)
	// GetDomainsSeries requests domains as a time series.
	//
	// Deprecated: the API has no domains;series endpoint (it answers 404
	// notFound), so this always returns an error for which IsNotFound is
	// true. Use GetDomains.
	GetDomainsSeries(ctx context.Context, request *GetAnalyticsDomainsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// Devices returns connected devices and query distribution.
	GetDevices(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error)
	GetDevicesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// Destinations returns queries by country or GAFAM company.
	GetDestinations(ctx context.Context, request *GetAnalyticsDestinationsRequest) (*AnalyticsResponse, error)
	GetDestinationsSeries(ctx context.Context, request *GetAnalyticsDestinationsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// QueryTypes returns counts by DNS query type (A, AAAA, etc.).
	GetQueryTypes(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error)
	GetQueryTypesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// Reasons returns counts by block reason (e.g. blocklist name).
	GetReasons(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error)
	GetReasonsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// IPs returns counts by client IP.
	GetIPs(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error)
	GetIPsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error)

	// DNSSEC returns counts by DNSSEC validation status.
	GetDNSSEC(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsDNSSECResponse, error)
	GetDNSSECSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsDNSSECTimeSeriesResponse, error)

	// Encryption returns counts by query encryption status.
	GetEncryption(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsEncryptionResponse, error)
	GetEncryptionSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsEncryptionTimeSeriesResponse, error)

	// IPVersions returns counts by IP version (4 or 6).
	GetIPVersions(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsIPVersionResponse, error)
	GetIPVersionsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsIPVersionTimeSeriesResponse, error)

	// Protocols returns counts by DNS protocol (DoH, DoT, DoQ, UDP, TCP).
	GetProtocols(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsProtocolResponse, error)
	GetProtocolsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsProtocolTimeSeriesResponse, error)
}

// AnalyticsDNSSECEntry is one row of the dnssec analytics response.
type AnalyticsDNSSECEntry struct {
	Validated bool `json:"validated"`
	Queries   int  `json:"queries"`
}

// AnalyticsDNSSECTimeSeriesEntry has queries as an array.
type AnalyticsDNSSECTimeSeriesEntry struct {
	Validated bool  `json:"validated"`
	Queries   []int `json:"queries"`
}

type analyticsDNSSECResponse struct {
	Data []*AnalyticsDNSSECEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
	} `json:"meta"`
}

type analyticsDNSSECTimeSeriesResponse struct {
	Data []*AnalyticsDNSSECTimeSeriesEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
		Series     AnalyticsSeriesInfo `json:"series"`
	} `json:"meta"`
}

// AnalyticsDNSSECResponse is the public response.
type AnalyticsDNSSECResponse struct {
	Data       []*AnalyticsDNSSECEntry
	Pagination AnalyticsPagination
}

// AnalyticsDNSSECTimeSeriesResponse is the public time-series response.
type AnalyticsDNSSECTimeSeriesResponse struct {
	Data       []*AnalyticsDNSSECTimeSeriesEntry
	Pagination AnalyticsPagination
	Series     AnalyticsSeriesInfo
}

// AnalyticsEncryptionEntry is one row of the encryption analytics response.
type AnalyticsEncryptionEntry struct {
	Encrypted bool `json:"encrypted"`
	Queries   int  `json:"queries"`
}

// AnalyticsEncryptionTimeSeriesEntry has queries as an array.
type AnalyticsEncryptionTimeSeriesEntry struct {
	Encrypted bool  `json:"encrypted"`
	Queries   []int `json:"queries"`
}

type analyticsEncryptionResponse struct {
	Data []*AnalyticsEncryptionEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
	} `json:"meta"`
}

type analyticsEncryptionTimeSeriesResponse struct {
	Data []*AnalyticsEncryptionTimeSeriesEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
		Series     AnalyticsSeriesInfo `json:"series"`
	} `json:"meta"`
}

// AnalyticsEncryptionResponse is the public response.
type AnalyticsEncryptionResponse struct {
	Data       []*AnalyticsEncryptionEntry
	Pagination AnalyticsPagination
}

// AnalyticsEncryptionTimeSeriesResponse is the public time-series response.
type AnalyticsEncryptionTimeSeriesResponse struct {
	Data       []*AnalyticsEncryptionTimeSeriesEntry
	Pagination AnalyticsPagination
	Series     AnalyticsSeriesInfo
}

// AnalyticsIPVersionEntry is one row of the ipVersions analytics response.
type AnalyticsIPVersionEntry struct {
	Version int `json:"version"`
	Queries int `json:"queries"`
}

// AnalyticsIPVersionTimeSeriesEntry has queries as an array.
type AnalyticsIPVersionTimeSeriesEntry struct {
	Version int   `json:"version"`
	Queries []int `json:"queries"`
}

type analyticsIPVersionResponse struct {
	Data []*AnalyticsIPVersionEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
	} `json:"meta"`
}

type analyticsIPVersionTimeSeriesResponse struct {
	Data []*AnalyticsIPVersionTimeSeriesEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
		Series     AnalyticsSeriesInfo `json:"series"`
	} `json:"meta"`
}

// AnalyticsIPVersionResponse is the public response.
type AnalyticsIPVersionResponse struct {
	Data       []*AnalyticsIPVersionEntry
	Pagination AnalyticsPagination
}

// AnalyticsIPVersionTimeSeriesResponse is the public time-series response.
type AnalyticsIPVersionTimeSeriesResponse struct {
	Data       []*AnalyticsIPVersionTimeSeriesEntry
	Pagination AnalyticsPagination
	Series     AnalyticsSeriesInfo
}

// AnalyticsProtocolEntry is one row of the protocols analytics response.
type AnalyticsProtocolEntry struct {
	Protocol DNSProtocol `json:"protocol"`
	Queries  int         `json:"queries"`
}

// AnalyticsProtocolTimeSeriesEntry has queries as an array.
type AnalyticsProtocolTimeSeriesEntry struct {
	Protocol DNSProtocol `json:"protocol"`
	Queries  []int       `json:"queries"`
}

type analyticsProtocolResponse struct {
	Data []*AnalyticsProtocolEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
	} `json:"meta"`
}

type analyticsProtocolTimeSeriesResponse struct {
	Data []*AnalyticsProtocolTimeSeriesEntry `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
		Series     AnalyticsSeriesInfo `json:"series"`
	} `json:"meta"`
}

// AnalyticsProtocolResponse is the public response.
type AnalyticsProtocolResponse struct {
	Data       []*AnalyticsProtocolEntry
	Pagination AnalyticsPagination
}

// AnalyticsProtocolTimeSeriesResponse is the public time-series response.
type AnalyticsProtocolTimeSeriesResponse struct {
	Data       []*AnalyticsProtocolTimeSeriesEntry
	Pagination AnalyticsPagination
	Series     AnalyticsSeriesInfo
}

type analyticsService struct {
	client *Client
}

// Compile-time check that analyticsService implements AnalyticsService.
var _ AnalyticsService = &analyticsService{}

// NewAnalyticsService creates a new analytics service.
func NewAnalyticsService(client *Client) AnalyticsService {
	return &analyticsService{
		client: client,
	}
}

// buildAnalyticsQuery converts AnalyticsOptions to url.Values.
func buildAnalyticsQuery(opts *AnalyticsOptions) url.Values {
	query := url.Values{}
	if opts == nil {
		return query
	}
	if opts.From != "" {
		query.Set("from", opts.From)
	}
	if opts.To != "" {
		query.Set("to", opts.To)
	}
	if opts.Limit > 0 {
		query.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Cursor != "" {
		query.Set("cursor", opts.Cursor)
	}
	if opts.Device != "" {
		query.Set("device", opts.Device)
	}
	return query
}

// buildTimeSeriesQuery adds time series parameters to the query.
func buildTimeSeriesQuery(opts *AnalyticsTimeSeriesOptions) url.Values {
	if opts == nil {
		return url.Values{}
	}
	query := buildAnalyticsQuery(&opts.AnalyticsOptions)
	if opts.Interval != "" {
		query.Set("interval", opts.Interval)
	}
	if opts.Alignment != "" {
		query.Set("alignment", opts.Alignment)
	}
	if opts.Timezone != "" {
		query.Set("timezone", opts.Timezone)
	}
	if opts.Partials != "" {
		query.Set("partials", opts.Partials)
	}
	return query
}

func analyticsPath(profileID, endpoint string) string {
	return fmt.Sprintf("%s/%s/%s", profileAPIPath(profileID), analyticsAPIPath, endpoint)
}

// GetStatus returns query counts by resolution status.
func (s *analyticsService) GetStatus(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "status")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics status: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics status: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetStatusSeries returns query counts by resolution status as time series.
func (s *analyticsService) GetStatusSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "status;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics status series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics status series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetDomains returns top queried domains.
func (s *analyticsService) GetDomains(ctx context.Context, request *GetAnalyticsDomainsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "domains")
	query := buildAnalyticsQuery(request.Options)
	if request.Status != "" {
		query.Set("status", string(request.Status))
	}
	if request.Root {
		query.Set("root", "true")
	}
	if request.Reason != "" {
		query.Set("reason", request.Reason)
	}

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics domains: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics domains: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetDomainsSeries requests top queried domains as a time series.
//
// Deprecated: the API answers 404 notFound; use GetDomains.
func (s *analyticsService) GetDomainsSeries(ctx context.Context, request *GetAnalyticsDomainsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "domains;series")
	query := buildTimeSeriesQuery(request.Options)
	if request.Status != "" {
		query.Set("status", string(request.Status))
	}
	if request.Root {
		query.Set("root", "true")
	}

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics domains series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics domains series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetDevices returns connected devices and query distribution.
func (s *analyticsService) GetDevices(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "devices")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics devices: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics devices: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetDevicesSeries returns connected devices and query distribution as time series.
func (s *analyticsService) GetDevicesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "devices;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics devices series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics devices series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetDestinations returns queries by country or GAFAM company.
func (s *analyticsService) GetDestinations(ctx context.Context, request *GetAnalyticsDestinationsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "destinations")
	query := buildAnalyticsQuery(request.Options)
	if request.Type != "" {
		query.Set("type", string(request.Type))
	}

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics destinations: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics destinations: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetDestinationsSeries returns queries by country or GAFAM company as time series.
func (s *analyticsService) GetDestinationsSeries(ctx context.Context, request *GetAnalyticsDestinationsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "destinations;series")
	query := buildTimeSeriesQuery(request.Options)
	if request.Type != "" {
		query.Set("type", string(request.Type))
	}

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics destinations series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics destinations series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetQueryTypes returns counts by DNS query type.
func (s *analyticsService) GetQueryTypes(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "queryTypes")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics queryTypes: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics queryTypes: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetQueryTypesSeries returns counts by DNS query type as a time series.
func (s *analyticsService) GetQueryTypesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "queryTypes;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics queryTypes series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics queryTypes series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetReasons returns counts by block reason.
func (s *analyticsService) GetReasons(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "reasons")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics reasons: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics reasons: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetReasonsSeries returns counts by block reason as a time series.
func (s *analyticsService) GetReasonsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "reasons;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics reasons series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics reasons series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetIPs returns counts by client IP.
func (s *analyticsService) GetIPs(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "ips")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics ips: %w", err)
	}

	response := analyticsResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics ips: %w", err)
	}

	return &AnalyticsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetIPsSeries returns counts by client IP as a time series.
func (s *analyticsService) GetIPsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "ips;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics ips series: %w", err)
	}

	response := analyticsTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics ips series: %w", err)
	}

	return &AnalyticsTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetDNSSEC returns DNSSEC validation analytics.
func (s *analyticsService) GetDNSSEC(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsDNSSECResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "dnssec")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics dnssec: %w", err)
	}

	response := analyticsDNSSECResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics dnssec: %w", err)
	}

	return &AnalyticsDNSSECResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetDNSSECSeries returns DNSSEC validation analytics as a time series.
func (s *analyticsService) GetDNSSECSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsDNSSECTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "dnssec;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics dnssec series: %w", err)
	}

	response := analyticsDNSSECTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics dnssec series: %w", err)
	}

	return &AnalyticsDNSSECTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetEncryption returns query encryption analytics.
func (s *analyticsService) GetEncryption(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsEncryptionResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "encryption")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics encryption: %w", err)
	}

	response := analyticsEncryptionResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics encryption: %w", err)
	}

	return &AnalyticsEncryptionResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetEncryptionSeries returns query encryption analytics as a time series.
func (s *analyticsService) GetEncryptionSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsEncryptionTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "encryption;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics encryption series: %w", err)
	}

	response := analyticsEncryptionTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics encryption series: %w", err)
	}

	return &AnalyticsEncryptionTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetIPVersions returns IP-version analytics.
func (s *analyticsService) GetIPVersions(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsIPVersionResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "ipVersions")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics ipVersions: %w", err)
	}

	response := analyticsIPVersionResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics ipVersions: %w", err)
	}

	return &AnalyticsIPVersionResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetIPVersionsSeries returns IP-version analytics as a time series.
func (s *analyticsService) GetIPVersionsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsIPVersionTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "ipVersions;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics ipVersions series: %w", err)
	}

	response := analyticsIPVersionTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics ipVersions series: %w", err)
	}

	return &AnalyticsIPVersionTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}

// GetProtocols returns DNS protocol analytics.
func (s *analyticsService) GetProtocols(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsProtocolResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "protocols")
	query := buildAnalyticsQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics protocols: %w", err)
	}

	response := analyticsProtocolResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics protocols: %w", err)
	}

	return &AnalyticsProtocolResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
	}, nil
}

// GetProtocolsSeries returns DNS protocol analytics as a time series.
func (s *analyticsService) GetProtocolsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsProtocolTimeSeriesResponse, error) {
	if request == nil {
		return nil, errNilRequest
	}
	path := analyticsPath(request.ProfileID, "protocols;series")
	query := buildTimeSeriesQuery(request.Options)

	req, err := s.client.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get analytics protocols series: %w", err)
	}

	response := analyticsProtocolTimeSeriesResponse{}
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("error making request to get analytics protocols series: %w", err)
	}

	return &AnalyticsProtocolTimeSeriesResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Series:     response.Meta.Series,
	}, nil
}
