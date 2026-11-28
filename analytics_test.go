package nextdns

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestAnalyticsStatusWithOptions(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/status")
		c.Equal(r.URL.Query().Get("from"), "-7d")
		c.Equal(r.URL.Query().Get("limit"), "100")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": [], "meta": {"pagination": {"cursor": ""}}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	_, err = client.Analytics.Status(ctx, &GetAnalyticsRequest{
		ProfileID: "abc123",
		Options: &AnalyticsOptions{
			From:  "-7d",
			Limit: 100,
		},
	})

	c.NoErr(err)
}

func TestAnalyticsDomains(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/domains")
		c.Equal(r.URL.Query().Get("status"), "blocked")
		c.Equal(r.URL.Query().Get("root"), "true")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"domain": "example.com", "queries": 500},
				{"domain": "www.example.org", "root": "example.org", "queries": 300},
				{"domain": "graph.facebook.com", "root": "facebook.com", "tracker": "facebook", "queries": 30}
			],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	resp, err := client.Analytics.Domains(ctx, &GetAnalyticsDomainsRequest{
		ProfileID: "abc123",
		Status:    []LogStatus{StatusBlocked},
		Root:      true,
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 3)
	c.Equal(resp.Data[0].Domain, "example.com")
	c.Equal(resp.Data[0].Root, "") // the API omits root when the domain is itself a root
	c.Equal(resp.Data[1].Domain, "www.example.org")
	c.Equal(resp.Data[1].Root, "example.org")
	c.Equal(resp.Data[2].Tracker, "facebook")
}

func TestAnalyticsIPsWithLimit(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/ips")
		c.Equal(r.URL.Query().Get("limit"), "50")

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[],"meta":{"pagination":{"cursor":""}}}`))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	_, err := client.Analytics.IPs(t.Context(), &GetAnalyticsRequest{
		ProfileID: "abc123",
		Options:   &AnalyticsOptions{Limit: 50},
	})
	c.NoErr(err)
}

func TestAnalyticsDomainsReasonFilter(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/domains")
		c.Equal(r.URL.Query().Get("status"), "blocked")
		c.Equal(r.URL.Query().Get("reason"), "blocklist:nextdns-recommended")

		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"data": [{"domain": "app-measurement.com", "queries": 42}], "meta": {"pagination": {"cursor": null}}}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.Domains(t.Context(), &GetAnalyticsDomainsRequest{
		ProfileID: "abc123",
		Status:    []LogStatus{StatusBlocked},
		Reason:    "blocklist:nextdns-recommended",
	})
	c.NoErr(err)
	c.Equal(resp.Data[0].Domain, "app-measurement.com")
}

func TestAnalyticsSeriesQuery(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/status;series")
		q := r.URL.Query()
		c.Equal(q.Get("from"), "-7d")
		c.Equal(q.Get("limit"), "2")
		c.Equal(q.Get("interval"), "1d")
		c.Equal(q.Get("alignment"), "clock")
		c.Equal(q.Get("partials"), "all")
		c.Equal(q.Get("timezone"), "Europe/Paris")
		_, err := w.Write([]byte(`{"data":[],"meta":{"pagination":{"cursor":null},"series":{"times":[],"interval":86400}}}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	_, err = client.Analytics.StatusSeries(t.Context(), &GetAnalyticsTimeSeriesRequest{
		ProfileID: "abc123",
		Options: &AnalyticsTimeSeriesOptions{
			From:      TimeAgo(7 * 24 * time.Hour),
			Limit:     2,
			Interval:  "1d",
			Alignment: AlignmentClock,
			Partials:  PartialsAll,
			Timezone:  "Europe/Paris",
		},
	})
	c.NoErr(err)
}

func TestAnalyticsDomainsStatusList(t *testing.T) {
	tests := []struct {
		name    string
		status  []LogStatus
		want    string
		present bool
	}{
		{"two_statuses", []LogStatus{StatusBlocked, StatusAllowed}, "blocked,allowed", true},
		{"nil", nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c.Equal(r.URL.Query().Get("status"), tt.want)
				c.Equal(r.URL.Query().Has("status"), tt.present)
				_, err := w.Write([]byte(`{"data":[],"meta":{"pagination":{"cursor":null}}}`))
				c.NoErr(err)
			}))
			defer ts.Close()

			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)

			_, err = client.Analytics.Domains(t.Context(), &GetAnalyticsDomainsRequest{ProfileID: "abc123", Status: tt.status})
			c.NoErr(err)
		})
	}
}

// firstRow returns the only row of data.
func firstRow[T any](c *is.I, data []*T) T {
	c.Helper()
	c.Equal(len(data), 1)
	return *data[0]
}

func checkSeries(c *is.I, s AnalyticsSeriesInfo) {
	c.Helper()
	c.Equal(s.Interval, 86400)
	c.Equal(len(s.Times), 2)
}

func TestAnalyticsRowsDecode(t *testing.T) {
	ip := AnalyticsIPEntry{
		IP:      "192.0.2.1",
		Network: &AnalyticsIPNetwork{ISP: "Example ISP", ASN: 64500},
		Geo:     &AnalyticsIPGeo{Latitude: 48.9, Longitude: 2.7, CountryCode: "FR", Country: "France", City: "Paris"},
		Queries: 3,
	}
	const ipRow = `{"ip":"192.0.2.1","network":{"cellular":false,"vpn":false,"isp":"Example ISP","asn":64500},"geo":{"latitude":48.9,"longitude":2.7,"countryCode":"FR","country":"France","city":"Paris"},"queries":%s}`

	tests := []struct {
		name, method, path, typ, row string
		want                         any // the decoded row
	}{
		{"status", "Status", "status", "", `{"status":"default","queries":120}`, AnalyticsStatusEntry{Status: StatusDefault, Queries: 120}},
		{"status_series", "StatusSeries", "status;series", "", `{"status":"default","queries":[1,2]}`, AnalyticsStatusTimeSeriesEntry{Status: StatusDefault, Queries: []int{1, 2}}},
		{"domains", "Domains", "domains", "", `{"domain":"app.example.com","root":"example.com","tracker":"example-tracker","queries":9}`, AnalyticsDomainEntry{Domain: "app.example.com", Root: "example.com", Tracker: "example-tracker", Queries: 9}},
		{"reasons", "Reasons", "reasons", "", `{"id":"blocklist:nextdns-recommended","name":"NextDNS Ads & Trackers Blocklist","queries":7}`, AnalyticsReasonEntry{ID: "blocklist:nextdns-recommended", Name: "NextDNS Ads & Trackers Blocklist", Queries: 7}},
		{"reasons_series", "ReasonsSeries", "reasons;series", "", `{"id":"blocklist:nextdns-recommended","name":"NextDNS Ads & Trackers Blocklist","queries":[1,2]}`, AnalyticsReasonTimeSeriesEntry{ID: "blocklist:nextdns-recommended", Name: "NextDNS Ads & Trackers Blocklist", Queries: []int{1, 2}}},
		{"query_types", "QueryTypes", "queryTypes", "", `{"type":28,"name":"AAAA","queries":50}`, AnalyticsQueryTypeEntry{Type: 28, Name: "AAAA", Queries: 50}},
		{"query_types_series", "QueryTypesSeries", "queryTypes;series", "", `{"type":28,"name":"AAAA","queries":[1,2]}`, AnalyticsQueryTypeTimeSeriesEntry{Type: 28, Name: "AAAA", Queries: []int{1, 2}}},
		// docs-only shape
		{"ips", "IPs", "ips", "", fmt.Sprintf(ipRow, "3"), ip},
		// docs-only shape
		{"ips_series", "IPsSeries", "ips;series", "", fmt.Sprintf(ipRow, "[1,2]"), AnalyticsIPTimeSeriesEntry{IP: ip.IP, Network: ip.Network, Geo: ip.Geo, Queries: []int{1, 2}}},
		// docs-only shape: model, localIp
		{"devices", "Devices", "devices", "", `{"id":"8TD1G","name":"Laptop","model":"MacBook Pro","localIp":"192.168.0.11","queries":3}`, AnalyticsDeviceEntry{ID: "8TD1G", Name: "Laptop", Model: "MacBook Pro", LocalIP: "192.168.0.11", Queries: 3}},
		// docs-only shape: model, localIp
		{"devices_series", "DevicesSeries", "devices;series", "", `{"id":"8TD1G","name":"Laptop","model":"MacBook Pro","localIp":"192.168.0.11","queries":[1,2]}`, AnalyticsDeviceTimeSeriesEntry{ID: "8TD1G", Name: "Laptop", Model: "MacBook Pro", LocalIP: "192.168.0.11", Queries: []int{1, 2}}},
		{"protocols", "Protocols", "protocols", "", `{"protocol":"DNS-over-HTTPS","queries":10}`, AnalyticsProtocolEntry{Protocol: ProtocolDoH, Queries: 10}},
		{"protocols_series", "ProtocolsSeries", "protocols;series", "", `{"protocol":"DNS-over-HTTPS","queries":[1,2]}`, AnalyticsProtocolTimeSeriesEntry{Protocol: ProtocolDoH, Queries: []int{1, 2}}},
		{"dnssec", "DNSSEC", "dnssec", "", `{"validated":true,"queries":4}`, AnalyticsDNSSECEntry{Validated: true, Queries: 4}},
		{"dnssec_series", "DNSSECSeries", "dnssec;series", "", `{"validated":true,"queries":[1,2]}`, AnalyticsDNSSECTimeSeriesEntry{Validated: true, Queries: []int{1, 2}}},
		{"encryption", "Encryption", "encryption", "", `{"encrypted":true,"queries":4}`, AnalyticsEncryptionEntry{Encrypted: true, Queries: 4}},
		{"encryption_series", "EncryptionSeries", "encryption;series", "", `{"encrypted":true,"queries":[1,2]}`, AnalyticsEncryptionTimeSeriesEntry{Encrypted: true, Queries: []int{1, 2}}},
		// docs-only shape
		{"ip_versions", "IPVersions", "ipVersions", "", `{"version":6,"queries":5}`, AnalyticsIPVersionEntry{Version: 6, Queries: 5}},
		// docs-only shape
		{"ip_versions_series", "IPVersionsSeries", "ipVersions;series", "", `{"version":6,"queries":[1,2]}`, AnalyticsIPVersionTimeSeriesEntry{Version: 6, Queries: []int{1, 2}}},
		{"destination_countries", "DestinationCountries", "destinations", "countries", `{"code":"US","name":"United States","domains":["example.com"],"queries":12}`, AnalyticsCountryEntry{Code: "US", Name: "United States", Domains: []string{"example.com"}, Queries: 12}},
		{"destination_countries_series", "DestinationCountriesSeries", "destinations;series", "countries", `{"code":"US","name":"United States","queries":[1,2]}`, AnalyticsCountryTimeSeriesEntry{Code: "US", Name: "United States", Queries: []int{1, 2}}},
		{"destination_companies", "DestinationCompanies", "destinations", "gafam", `{"company":"google","queries":5}`, AnalyticsCompanyEntry{Company: "google", Queries: 5}},
		{"destination_companies_series", "DestinationCompaniesSeries", "destinations;series", "gafam", `{"company":"google","queries":[1,2]}`, AnalyticsCompanyTimeSeriesEntry{Company: "google", Queries: []int{1, 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			series := strings.HasSuffix(tt.path, ";series")
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c.Equal(r.URL.Path, "/profiles/abc123/analytics/"+tt.path)
				c.Equal(r.URL.Query().Get("type"), tt.typ)
				meta := `"pagination":{"cursor":null}`
				if series {
					meta += `,"series":{"times":["2026-11-27T00:00:00.000Z","2026-11-28T00:00:00.000Z"],"interval":86400}`
				}
				_, err := w.Write([]byte(`{"data":[` + tt.row + `],"meta":{` + meta + `}}`))
				c.NoErr(err)
			}))
			defer ts.Close()

			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)
			m := reflect.ValueOf(client.Analytics).MethodByName(tt.method)
			c.True(m.IsValid())
			req := reflect.New(m.Type().In(1).Elem())
			req.Elem().FieldByName("ProfileID").SetString("abc123")

			out := m.Call([]reflect.Value{reflect.ValueOf(t.Context()), req})
			c.True(out[1].IsNil()) // no error
			resp := out[0].Elem()
			data := resp.FieldByName("Data")
			c.Equal(data.Len(), 1)
			c.Equal(data.Index(0).Elem().Interface(), tt.want)
			info := resp.FieldByName("Series")
			c.Equal(info.IsValid(), series)
			if series {
				got, ok := reflect.TypeAssert[AnalyticsSeriesInfo](info)
				c.True(ok)
				checkSeries(c, got)
			}
		})
	}
}

func TestAnalyticsRowsDecodeOptionalKeysAbsent(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body string
		switch r.URL.Path {
		case "/profiles/abc123/analytics/domains":
			body = `{"data":[{"domain":"example.org","queries":4}],"meta":{"pagination":{"cursor":null}}}`
		case "/profiles/abc123/analytics/destinations":
			body = `{"data":[{"code":"US","name":"United States","queries":12}],"meta":{"pagination":{"cursor":null}}}`
		case "/profiles/abc123/analytics/destinations;series":
			body = `{"data":[{"code":"US","name":"United States","queries":[1,2]}],"meta":{"pagination":{"cursor":null},"series":{"times":["2026-11-27T00:00:00.000Z","2026-11-28T00:00:00.000Z"],"interval":86400}}}`
		default:
			body = `{"data":[],"meta":{"pagination":{"cursor":null}}}`
		}
		_, err := w.Write([]byte(body))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)
	ctx := t.Context()

	domains, err := client.Analytics.Domains(ctx, &GetAnalyticsDomainsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(firstRow(c, domains.Data), AnalyticsDomainEntry{Domain: "example.org", Queries: 4}) // no root, no tracker
	c.Equal(domains.Pagination.Cursor, "")                                                      // "cursor": null

	countries, err := client.Analytics.DestinationCountries(ctx, &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(firstRow(c, countries.Data).Domains, nil)

	series, err := client.Analytics.DestinationCountriesSeries(ctx, &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(firstRow(c, series.Data), AnalyticsCountryTimeSeriesEntry{Code: "US", Name: "United States", Queries: []int{1, 2}})

	status, err := client.Analytics.Status(ctx, &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(status.Data), 0) // "data": []
}
