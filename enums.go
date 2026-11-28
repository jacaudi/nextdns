package nextdns

// LogStatus identifies the resolution status of a DNS query.
type LogStatus string

// LogStatus values returned by the NextDNS logs endpoint.
const (
	StatusDefault LogStatus = "default"
	StatusBlocked LogStatus = "blocked"
	StatusAllowed LogStatus = "allowed"
	StatusError   LogStatus = "error"
)

// String implements fmt.Stringer.
func (s LogStatus) String() string { return string(s) }

// ProfileRole is the caller's access level on a profile, as listed by
// Profiles.List.
type ProfileRole string

// ProfileRole values. The API returns owner for the account's own profiles;
// editor and viewer are the dashboard's roles for profiles shared with it.
const (
	ProfileRoleOwner  ProfileRole = "owner"
	ProfileRoleEditor ProfileRole = "editor"
	ProfileRoleViewer ProfileRole = "viewer"
)

// String implements fmt.Stringer.
func (r ProfileRole) String() string { return string(r) }

// SortOrder selects the ordering of log query results.
type SortOrder string

// SortOrder values accepted by the NextDNS logs endpoint.
const (
	SortAsc  SortOrder = "asc"
	SortDesc SortOrder = "desc"
)

// String implements fmt.Stringer.
func (s SortOrder) String() string { return string(s) }

// TimeSeriesInterval is the width of one time-series window: "1h", "1d", or
// a number of seconds such as "3600". Empty lets the API choose.
type TimeSeriesInterval string

// String implements fmt.Stringer.
func (i TimeSeriesInterval) String() string { return string(i) }

// TimeSeriesAlignment selects how time-series windows line up.
type TimeSeriesAlignment string

// TimeSeriesAlignment values accepted by the analytics series endpoints.
const (
	AlignmentStart TimeSeriesAlignment = "start"
	AlignmentEnd   TimeSeriesAlignment = "end"
	AlignmentClock TimeSeriesAlignment = "clock"
)

// String implements fmt.Stringer.
func (a TimeSeriesAlignment) String() string { return string(a) }

// TimeSeriesPartials selects which incomplete windows a time series keeps.
type TimeSeriesPartials string

// TimeSeriesPartials values accepted by the analytics series endpoints.
const (
	PartialsNone  TimeSeriesPartials = "none"
	PartialsStart TimeSeriesPartials = "start"
	PartialsEnd   TimeSeriesPartials = "end"
	PartialsAll   TimeSeriesPartials = "all"
)

// String implements fmt.Stringer.
func (p TimeSeriesPartials) String() string { return string(p) }

// DNSProtocol identifies the wire protocol used for a DNS query.
type DNSProtocol string

// DNSProtocol values returned by the NextDNS analytics protocols endpoint.
const (
	ProtocolDoH DNSProtocol = "DNS-over-HTTPS"
	ProtocolDoT DNSProtocol = "DNS-over-TLS"
	ProtocolDoQ DNSProtocol = "DNS-over-QUIC"
	ProtocolUDP DNSProtocol = "UDP"
	ProtocolTCP DNSProtocol = "TCP"
)

// String implements fmt.Stringer.
func (p DNSProtocol) String() string { return string(p) }

// LogRetention is the configured log retention period, in seconds, as
// accepted by the NextDNS settings/logs endpoint.
type LogRetention int

// LogRetention values accepted by the NextDNS settings/logs endpoint, in seconds.
const (
	Retention1d   LogRetention = 86400
	Retention7d   LogRetention = 604800
	Retention30d  LogRetention = 2592000
	Retention90d  LogRetention = 7776000
	Retention180d LogRetention = 15552000
	Retention365d LogRetention = 31536000
)

// LogLocation is the region where a profile's logs are stored. The API may
// return a value not listed here; it decodes unchanged.
type LogLocation string

// LogLocation values accepted by the NextDNS settings/logs endpoint.
const (
	LogLocationUS LogLocation = "us"
	LogLocationEU LogLocation = "eu"
	LogLocationCH LogLocation = "ch"
)

// String implements fmt.Stringer.
func (l LogLocation) String() string { return string(l) }
