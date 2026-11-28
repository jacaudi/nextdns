package nextdns

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const analyticsAPIPath = "analytics"

// AnalyticsOptions contains common parameters for all analytics endpoints.
type AnalyticsOptions struct {
	From   TimeRef // Start of the range; empty means the API default
	To     TimeRef // End of the range; empty means now
	Limit  int     // Results per page (1-500, default 10, per the API docs; SDK does not enforce)
	Cursor string  // Pagination cursor
	Device string  // Filter by device ID
}

// AnalyticsTimeSeriesOptions extends AnalyticsOptions with time series parameters.
type AnalyticsTimeSeriesOptions struct {
	AnalyticsOptions
	Interval  TimeSeriesInterval  // Window duration
	Alignment TimeSeriesAlignment // How windows line up
	Timezone  string              // IANA timezone (e.g., "America/New_York") for clock alignment
	Partials  TimeSeriesPartials  // Which incomplete windows to keep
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

// AnalyticsResponse is one page of analytics rows of type T.
type AnalyticsResponse[T any] struct {
	Data       []*T
	Pagination AnalyticsPagination
}

// AnalyticsTimeSeriesResponse is one page of time-series analytics rows of
// type T; each row's Queries has one count per window in Series.Times.
type AnalyticsTimeSeriesResponse[T any] struct {
	Data       []*T
	Pagination AnalyticsPagination
	Series     AnalyticsSeriesInfo
}

// analyticsBody is the wire shape of every analytics response.
type analyticsBody[T any] struct {
	Data []*T `json:"data"`
	Meta struct {
		Pagination AnalyticsPagination `json:"pagination"`
		Series     AnalyticsSeriesInfo `json:"series"`
	} `json:"meta"`
}

// Request types for analytics endpoints

// GetAnalyticsRequest selects a profile and the options for one analytics page.
type GetAnalyticsRequest struct {
	ProfileID string
	Options   *AnalyticsOptions
}

// GetAnalyticsTimeSeriesRequest selects a profile and the options for one
// time-series analytics page.
type GetAnalyticsTimeSeriesRequest struct {
	ProfileID string
	Options   *AnalyticsTimeSeriesOptions
}

// GetAnalyticsDomainsRequest includes domain-specific filters.
type GetAnalyticsDomainsRequest struct {
	ProfileID string
	Options   *AnalyticsOptions
	Status    []LogStatus // Filter: any of default, blocked, allowed; nil means all
	Root      bool        // Aggregate by root domain
	// Reason filters by one reason ID from GetReasons, e.g.
	// "blocklist:nextdns-recommended" or "denylist". It does not imply a Status.
	Reason string
}

// AnalyticsStatusEntry is one row of the status analytics response.
type AnalyticsStatusEntry struct {
	Status  LogStatus `json:"status"`
	Queries int       `json:"queries"`
}

// AnalyticsStatusTimeSeriesEntry is one row of the status;series response.
type AnalyticsStatusTimeSeriesEntry struct {
	Status  LogStatus `json:"status"`
	Queries []int     `json:"queries"`
}

// AnalyticsDomainEntry is one row of the domains analytics response.
type AnalyticsDomainEntry struct {
	Domain string `json:"domain"`
	// Root is the registrable domain; the API omits it when Domain is itself a root.
	Root string `json:"root,omitempty"`
	// Tracker names the tracker the domain belongs to, when known.
	Tracker string `json:"tracker,omitempty"`
	Queries int    `json:"queries"`
}

// AnalyticsReasonEntry is one row of the reasons analytics response.
type AnalyticsReasonEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Queries int    `json:"queries"`
}

// AnalyticsReasonTimeSeriesEntry is one row of the reasons;series response.
type AnalyticsReasonTimeSeriesEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Queries []int  `json:"queries"`
}

// AnalyticsQueryTypeEntry is one row of the queryTypes analytics response.
type AnalyticsQueryTypeEntry struct {
	Type    int    `json:"type"` // the numeric DNS type, e.g. 28
	Name    string `json:"name"` // e.g. "AAAA"
	Queries int    `json:"queries"`
}

// AnalyticsQueryTypeTimeSeriesEntry is one row of the queryTypes;series response.
type AnalyticsQueryTypeTimeSeriesEntry struct {
	Type    int    `json:"type"`
	Name    string `json:"name"`
	Queries []int  `json:"queries"`
}

// AnalyticsIPNetwork describes the network a client IP belongs to.
type AnalyticsIPNetwork struct {
	Cellular bool   `json:"cellular"`
	VPN      bool   `json:"vpn"`
	ISP      string `json:"isp"`
	ASN      int    `json:"asn"`
}

// AnalyticsIPGeo is the location of a client IP.
type AnalyticsIPGeo struct {
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	CountryCode string  `json:"countryCode"`
	Country     string  `json:"country"`
	City        string  `json:"city"`
}

// AnalyticsIPEntry is one row of the ips analytics response.
type AnalyticsIPEntry struct {
	IP      string              `json:"ip"`
	Network *AnalyticsIPNetwork `json:"network,omitempty"`
	Geo     *AnalyticsIPGeo     `json:"geo,omitempty"`
	Queries int                 `json:"queries"`
}

// AnalyticsIPTimeSeriesEntry is one row of the ips;series response.
type AnalyticsIPTimeSeriesEntry struct {
	IP      string              `json:"ip"`
	Network *AnalyticsIPNetwork `json:"network,omitempty"`
	Geo     *AnalyticsIPGeo     `json:"geo,omitempty"`
	Queries []int               `json:"queries"`
}

// AnalyticsDeviceEntry is one row of the devices analytics response.
type AnalyticsDeviceEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Model   string `json:"model,omitempty"`
	LocalIP string `json:"localIp,omitempty"`
	Queries int    `json:"queries"`
}

// AnalyticsDeviceTimeSeriesEntry is one row of the devices;series response.
type AnalyticsDeviceTimeSeriesEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Model   string `json:"model,omitempty"`
	LocalIP string `json:"localIp,omitempty"`
	Queries []int  `json:"queries"`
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

// AnalyticsCountryEntry is one row of the destinations response for countries.
type AnalyticsCountryEntry struct {
	Code    string   `json:"code"` // ISO 3166-1 alpha-2
	Name    string   `json:"name"`
	Domains []string `json:"domains,omitempty"` // sample of domains resolved to the country
	Queries int      `json:"queries"`
}

// AnalyticsCountryTimeSeriesEntry is one row of the destinations;series
// response for countries.
type AnalyticsCountryTimeSeriesEntry struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Queries []int  `json:"queries"`
}

// AnalyticsCompanyEntry is one row of the destinations response for companies.
type AnalyticsCompanyEntry struct {
	Company string `json:"company"` // e.g. "google", or "others"
	Queries int    `json:"queries"`
}

// AnalyticsCompanyTimeSeriesEntry is one row of the destinations;series
// response for companies.
type AnalyticsCompanyTimeSeriesEntry struct {
	Company string `json:"company"`
	Queries []int  `json:"queries"`
}

// AnalyticsService provides access to NextDNS analytics data.
type AnalyticsService struct {
	client *Client
}

// buildAnalyticsQuery converts AnalyticsOptions to url.Values.
func buildAnalyticsQuery(opts *AnalyticsOptions) url.Values {
	query := url.Values{}
	if opts == nil {
		return query
	}
	if opts.From != "" {
		query.Set("from", string(opts.From))
	}
	if opts.To != "" {
		query.Set("to", string(opts.To))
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
		query.Set("interval", string(opts.Interval))
	}
	if opts.Alignment != "" {
		query.Set("alignment", string(opts.Alignment))
	}
	if opts.Timezone != "" {
		query.Set("timezone", opts.Timezone)
	}
	if opts.Partials != "" {
		query.Set("partials", string(opts.Partials))
	}
	return query
}

func analyticsPath(profileID, endpoint string) string {
	return fmt.Sprintf("%s/%s/%s", profileAPIPath(profileID), analyticsAPIPath, endpoint)
}

// fetch GETs one analytics endpoint and wraps any error with op.
func (s *AnalyticsService) fetch[T any](ctx context.Context, op, profileID, endpoint string, query url.Values) (*analyticsBody[T], error) {
	req, err := s.client.newRequest(http.MethodGet, analyticsPath(profileID, endpoint), query, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	var body analyticsBody[T]
	if err := s.client.do(ctx, req, &body); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &body, nil
}

// list fetches one page of endpoint, with extra added to the query.
func (s *AnalyticsService) list[T any](ctx context.Context, op, endpoint string, request *GetAnalyticsRequest, extra url.Values) (*AnalyticsResponse[T], error) {
	if request == nil {
		return nil, fmt.Errorf("%s: %w", op, errNilRequest)
	}
	query := buildAnalyticsQuery(request.Options)
	maps.Copy(query, extra)
	body, err := s.fetch[T](ctx, op, request.ProfileID, endpoint, query)
	if err != nil {
		return nil, err
	}
	return &AnalyticsResponse[T]{Data: body.Data, Pagination: body.Meta.Pagination}, nil
}

// series fetches one time-series page of endpoint, with extra added to the query.
func (s *AnalyticsService) series[T any](ctx context.Context, op, endpoint string, request *GetAnalyticsTimeSeriesRequest, extra url.Values) (*AnalyticsTimeSeriesResponse[T], error) {
	if request == nil {
		return nil, fmt.Errorf("%s: %w", op, errNilRequest)
	}
	query := buildTimeSeriesQuery(request.Options)
	maps.Copy(query, extra)
	body, err := s.fetch[T](ctx, op, request.ProfileID, endpoint+";series", query)
	if err != nil {
		return nil, err
	}
	return &AnalyticsTimeSeriesResponse[T]{Data: body.Data, Pagination: body.Meta.Pagination, Series: body.Meta.Series}, nil
}

// GetStatus returns query counts by resolution status (default, blocked, allowed).
func (s *AnalyticsService) GetStatus(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsStatusEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsStatusEntry](ctx, "analytics status", "status", request, nil)
}

// GetStatusSeries returns query counts by resolution status (default, blocked, allowed), as a time series.
func (s *AnalyticsService) GetStatusSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsStatusTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsStatusTimeSeriesEntry](ctx, "analytics status series", "status", request, nil)
}

// GetDomains returns the most queried domains.
func (s *AnalyticsService) GetDomains(ctx context.Context, request *GetAnalyticsDomainsRequest) (*AnalyticsResponse[AnalyticsDomainEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	if request == nil {
		return nil, fmt.Errorf("analytics domains: %w", errNilRequest)
	}
	query := buildAnalyticsQuery(request.Options)
	if len(request.Status) > 0 {
		status := make([]string, len(request.Status))
		for i, st := range request.Status {
			status[i] = string(st)
		}
		query.Set("status", strings.Join(status, ","))
	}
	if request.Root {
		query.Set("root", "true")
	}
	if request.Reason != "" {
		query.Set("reason", request.Reason)
	}

	body, err := s.fetch[AnalyticsDomainEntry](ctx, "analytics domains", request.ProfileID, "domains", query)
	if err != nil {
		return nil, err
	}
	return &AnalyticsResponse[AnalyticsDomainEntry]{Data: body.Data, Pagination: body.Meta.Pagination}, nil
}

// GetDevices returns query counts by device.
func (s *AnalyticsService) GetDevices(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsDeviceEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsDeviceEntry](ctx, "analytics devices", "devices", request, nil)
}

// GetDevicesSeries returns query counts by device, as a time series.
func (s *AnalyticsService) GetDevicesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsDeviceTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsDeviceTimeSeriesEntry](ctx, "analytics devices series", "devices", request, nil)
}

// GetQueryTypes returns query counts by DNS query type (A, AAAA, …).
func (s *AnalyticsService) GetQueryTypes(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsQueryTypeEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsQueryTypeEntry](ctx, "analytics query types", "queryTypes", request, nil)
}

// GetQueryTypesSeries returns query counts by DNS query type (A, AAAA, …), as a time series.
func (s *AnalyticsService) GetQueryTypesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsQueryTypeTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsQueryTypeTimeSeriesEntry](ctx, "analytics query types series", "queryTypes", request, nil)
}

// GetReasons returns query counts by block or allow reason (e.g. blocklist name).
func (s *AnalyticsService) GetReasons(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsReasonEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsReasonEntry](ctx, "analytics reasons", "reasons", request, nil)
}

// GetReasonsSeries returns query counts by block or allow reason (e.g. blocklist name), as a time series.
func (s *AnalyticsService) GetReasonsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsReasonTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsReasonTimeSeriesEntry](ctx, "analytics reasons series", "reasons", request, nil)
}

// GetIPs returns query counts by client IP.
func (s *AnalyticsService) GetIPs(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsIPEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsIPEntry](ctx, "analytics ips", "ips", request, nil)
}

// GetIPsSeries returns query counts by client IP, as a time series.
func (s *AnalyticsService) GetIPsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsIPTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsIPTimeSeriesEntry](ctx, "analytics ips series", "ips", request, nil)
}

// GetDNSSEC returns query counts by DNSSEC validation.
func (s *AnalyticsService) GetDNSSEC(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsDNSSECEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsDNSSECEntry](ctx, "analytics dnssec", "dnssec", request, nil)
}

// GetDNSSECSeries returns query counts by DNSSEC validation, as a time series.
func (s *AnalyticsService) GetDNSSECSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsDNSSECTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsDNSSECTimeSeriesEntry](ctx, "analytics dnssec series", "dnssec", request, nil)
}

// GetEncryption returns query counts by whether the query was encrypted.
func (s *AnalyticsService) GetEncryption(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsEncryptionEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsEncryptionEntry](ctx, "analytics encryption", "encryption", request, nil)
}

// GetEncryptionSeries returns query counts by whether the query was encrypted, as a time series.
func (s *AnalyticsService) GetEncryptionSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsEncryptionTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsEncryptionTimeSeriesEntry](ctx, "analytics encryption series", "encryption", request, nil)
}

// GetIPVersions returns query counts by IP version (4 or 6).
func (s *AnalyticsService) GetIPVersions(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsIPVersionEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsIPVersionEntry](ctx, "analytics ip versions", "ipVersions", request, nil)
}

// GetIPVersionsSeries returns query counts by IP version (4 or 6), as a time series.
func (s *AnalyticsService) GetIPVersionsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsIPVersionTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsIPVersionTimeSeriesEntry](ctx, "analytics ip versions series", "ipVersions", request, nil)
}

// GetProtocols returns query counts by DNS protocol (DoH, DoT, DoQ, UDP, TCP).
func (s *AnalyticsService) GetProtocols(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsProtocolEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.list[AnalyticsProtocolEntry](ctx, "analytics protocols", "protocols", request, nil)
}

// GetProtocolsSeries returns query counts by DNS protocol (DoH, DoT, DoQ, UDP, TCP), as a time series.
func (s *AnalyticsService) GetProtocolsSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsProtocolTimeSeriesEntry], error) { //nolint:tricorder // getter: the Analytics methods are renamed together in their own breaking change
	return s.series[AnalyticsProtocolTimeSeriesEntry](ctx, "analytics protocols series", "protocols", request, nil)
}

// DestinationCountries returns query counts by the country the resolved domains are hosted in.
func (s *AnalyticsService) DestinationCountries(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsCountryEntry], error) {
	return s.list[AnalyticsCountryEntry](ctx, "analytics destination countries", "destinations", request, url.Values{"type": {"countries"}})
}

// DestinationCountriesSeries returns query counts by the country the resolved domains are hosted in, as a time series.
func (s *AnalyticsService) DestinationCountriesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsCountryTimeSeriesEntry], error) {
	return s.series[AnalyticsCountryTimeSeriesEntry](ctx, "analytics destination countries series", "destinations", request, url.Values{"type": {"countries"}})
}

// DestinationCompanies returns query counts by the company (Google, Apple, Facebook, Amazon, Microsoft, or others) the resolved domains belong to.
func (s *AnalyticsService) DestinationCompanies(ctx context.Context, request *GetAnalyticsRequest) (*AnalyticsResponse[AnalyticsCompanyEntry], error) {
	return s.list[AnalyticsCompanyEntry](ctx, "analytics destination companies", "destinations", request, url.Values{"type": {"gafam"}})
}

// DestinationCompaniesSeries returns query counts by the company (Google, Apple, Facebook, Amazon, Microsoft, or others) the resolved domains belong to, as a time series.
func (s *AnalyticsService) DestinationCompaniesSeries(ctx context.Context, request *GetAnalyticsTimeSeriesRequest) (*AnalyticsTimeSeriesResponse[AnalyticsCompanyTimeSeriesEntry], error) {
	return s.series[AnalyticsCompanyTimeSeriesEntry](ctx, "analytics destination companies series", "destinations", request, url.Values{"type": {"gafam"}})
}
