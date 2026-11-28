package nextdns

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestAnalyticsGetStatusWithOptions(t *testing.T) {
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

	ctx := context.Background()
	_, err = client.Analytics.GetStatus(ctx, &GetAnalyticsRequest{
		ProfileID: "abc123",
		Options: &AnalyticsOptions{
			From:  "-7d",
			Limit: 100,
		},
	})

	c.NoErr(err)
}

func TestAnalyticsGetDomains(t *testing.T) {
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

	ctx := context.Background()
	resp, err := client.Analytics.GetDomains(ctx, &GetAnalyticsDomainsRequest{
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

func TestAnalyticsGetIPsWithLimit(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/ips")
		c.Equal(r.URL.Query().Get("limit"), "50")

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[],"meta":{"pagination":{"cursor":""}}}`))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	_, err := client.Analytics.GetIPs(context.Background(), &GetAnalyticsRequest{
		ProfileID: "abc123",
		Options:   &AnalyticsOptions{Limit: 50},
	})
	c.NoErr(err)
}

func TestAnalyticsGetDomainsReasonFilter(t *testing.T) {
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

	resp, err := client.Analytics.GetDomains(context.Background(), &GetAnalyticsDomainsRequest{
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

	_, err = client.Analytics.GetStatusSeries(t.Context(), &GetAnalyticsTimeSeriesRequest{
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

			_, err = client.Analytics.GetDomains(t.Context(), &GetAnalyticsDomainsRequest{ProfileID: "abc123", Status: tt.status})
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
	req := &GetAnalyticsRequest{ProfileID: "abc123"}
	sreq := &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"}
	ip := AnalyticsIPEntry{
		IP:      "192.0.2.1",
		Network: &AnalyticsIPNetwork{ISP: "Example ISP", ASN: 64500},
		Geo:     &AnalyticsIPGeo{Latitude: 48.9, Longitude: 2.7, CountryCode: "FR", Country: "France", City: "Paris"},
		Queries: 3,
	}
	const ipRow = `{"ip":"192.0.2.1","network":{"cellular":false,"vpn":false,"isp":"Example ISP","asn":64500},"geo":{"latitude":48.9,"longitude":2.7,"countryCode":"FR","country":"France","city":"Paris"},"queries":%s}`

	tests := []struct {
		name, path, typ, row string
		check                func(ctx context.Context, c *is.I, a *AnalyticsService)
	}{
		{"status", "status", "", `{"status":"default","queries":120}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetStatus(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsStatusEntry{Status: StatusDefault, Queries: 120})
		}},
		{"status_series", "status;series", "", `{"status":"default","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetStatusSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsStatusTimeSeriesEntry{Status: StatusDefault, Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"domains", "domains", "", `{"domain":"app.example.com","root":"example.com","tracker":"example-tracker","queries":9}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetDomains(ctx, &GetAnalyticsDomainsRequest{ProfileID: "abc123"})
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsDomainEntry{Domain: "app.example.com", Root: "example.com", Tracker: "example-tracker", Queries: 9})
		}},
		{"reasons", "reasons", "", `{"id":"blocklist:nextdns-recommended","name":"NextDNS Ads & Trackers Blocklist","queries":7}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetReasons(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsReasonEntry{ID: "blocklist:nextdns-recommended", Name: "NextDNS Ads & Trackers Blocklist", Queries: 7})
		}},
		{"reasons_series", "reasons;series", "", `{"id":"blocklist:nextdns-recommended","name":"NextDNS Ads & Trackers Blocklist","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetReasonsSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsReasonTimeSeriesEntry{ID: "blocklist:nextdns-recommended", Name: "NextDNS Ads & Trackers Blocklist", Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"query_types", "queryTypes", "", `{"type":28,"name":"AAAA","queries":50}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetQueryTypes(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsQueryTypeEntry{Type: 28, Name: "AAAA", Queries: 50})
		}},
		{"query_types_series", "queryTypes;series", "", `{"type":28,"name":"AAAA","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetQueryTypesSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsQueryTypeTimeSeriesEntry{Type: 28, Name: "AAAA", Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		// docs-only shape
		{"ips", "ips", "", fmt.Sprintf(ipRow, "3"), func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetIPs(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), ip)
		}},
		// docs-only shape
		{"ips_series", "ips;series", "", fmt.Sprintf(ipRow, "[1,2]"), func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetIPsSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsIPTimeSeriesEntry{IP: ip.IP, Network: ip.Network, Geo: ip.Geo, Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		// docs-only shape: model, localIp
		{"devices", "devices", "", `{"id":"8TD1G","name":"Laptop","model":"MacBook Pro","localIp":"192.168.0.11","queries":3}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetDevices(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsDeviceEntry{ID: "8TD1G", Name: "Laptop", Model: "MacBook Pro", LocalIP: "192.168.0.11", Queries: 3})
		}},
		// docs-only shape: model, localIp
		{"devices_series", "devices;series", "", `{"id":"8TD1G","name":"Laptop","model":"MacBook Pro","localIp":"192.168.0.11","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetDevicesSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsDeviceTimeSeriesEntry{ID: "8TD1G", Name: "Laptop", Model: "MacBook Pro", LocalIP: "192.168.0.11", Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"protocols", "protocols", "", `{"protocol":"DNS-over-HTTPS","queries":10}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetProtocols(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsProtocolEntry{Protocol: ProtocolDoH, Queries: 10})
		}},
		{"protocols_series", "protocols;series", "", `{"protocol":"DNS-over-HTTPS","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetProtocolsSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsProtocolTimeSeriesEntry{Protocol: ProtocolDoH, Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"dnssec", "dnssec", "", `{"validated":true,"queries":4}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetDNSSEC(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsDNSSECEntry{Validated: true, Queries: 4})
		}},
		{"dnssec_series", "dnssec;series", "", `{"validated":true,"queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetDNSSECSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsDNSSECTimeSeriesEntry{Validated: true, Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"encryption", "encryption", "", `{"encrypted":true,"queries":4}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetEncryption(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsEncryptionEntry{Encrypted: true, Queries: 4})
		}},
		{"encryption_series", "encryption;series", "", `{"encrypted":true,"queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetEncryptionSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsEncryptionTimeSeriesEntry{Encrypted: true, Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		// docs-only shape
		{"ip_versions", "ipVersions", "", `{"version":6,"queries":5}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetIPVersions(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsIPVersionEntry{Version: 6, Queries: 5})
		}},
		// docs-only shape
		{"ip_versions_series", "ipVersions;series", "", `{"version":6,"queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.GetIPVersionsSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsIPVersionTimeSeriesEntry{Version: 6, Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"destination_countries", "destinations", "countries", `{"code":"US","name":"United States","domains":["example.com"],"queries":12}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.DestinationCountries(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsCountryEntry{Code: "US", Name: "United States", Domains: []string{"example.com"}, Queries: 12})
		}},
		{"destination_countries_series", "destinations;series", "countries", `{"code":"US","name":"United States","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.DestinationCountriesSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsCountryTimeSeriesEntry{Code: "US", Name: "United States", Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
		{"destination_companies", "destinations", "gafam", `{"company":"google","queries":5}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.DestinationCompanies(ctx, req)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsCompanyEntry{Company: "google", Queries: 5})
		}},
		{"destination_companies_series", "destinations;series", "gafam", `{"company":"google","queries":[1,2]}`, func(ctx context.Context, c *is.I, a *AnalyticsService) {
			r, err := a.DestinationCompaniesSeries(ctx, sreq)
			c.NoErr(err)
			c.Equal(firstRow(c, r.Data), AnalyticsCompanyTimeSeriesEntry{Company: "google", Queries: []int{1, 2}})
			checkSeries(c, r.Series)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c.Equal(r.URL.Path, "/profiles/abc123/analytics/"+tt.path)
				c.Equal(r.URL.Query().Get("type"), tt.typ)
				meta := `"pagination":{"cursor":null}`
				if strings.HasSuffix(tt.path, ";series") {
					meta += `,"series":{"times":["2026-11-27T00:00:00.000Z","2026-11-28T00:00:00.000Z"],"interval":86400}`
				}
				_, err := w.Write([]byte(`{"data":[` + tt.row + `],"meta":{` + meta + `}}`))
				c.NoErr(err)
			}))
			defer ts.Close()

			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)
			tt.check(t.Context(), c, client.Analytics)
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

	domains, err := client.Analytics.GetDomains(ctx, &GetAnalyticsDomainsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(firstRow(c, domains.Data), AnalyticsDomainEntry{Domain: "example.org", Queries: 4}) // no root, no tracker
	c.Equal(domains.Pagination.Cursor, "")                                                      // "cursor": null

	countries, err := client.Analytics.DestinationCountries(ctx, &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(firstRow(c, countries.Data).Domains, nil)

	series, err := client.Analytics.DestinationCountriesSeries(ctx, &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(firstRow(c, series.Data), AnalyticsCountryTimeSeriesEntry{Code: "US", Name: "United States", Queries: []int{1, 2}})

	status, err := client.Analytics.GetStatus(ctx, &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(status.Data), 0) // "data": []
}
