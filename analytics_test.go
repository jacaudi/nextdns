package nextdns

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestAnalyticsResponseUnmarshal(t *testing.T) {
	c := is.New(t)

	jsonData := `{
		"data": [
			{"status": "default", "queries": 1000},
			{"status": "blocked", "queries": 50}
		],
		"meta": {
			"pagination": {"cursor": "abc123"}
		}
	}`

	var resp analyticsResponse
	err := json.Unmarshal([]byte(jsonData), &resp)
	c.NoErr(err)

	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].ID, "default")
	c.Equal(resp.Data[0].Queries, 1000)
	c.Equal(resp.Data[1].ID, "blocked")
	c.Equal(resp.Meta.Pagination.Cursor, "abc123")
}

func TestAnalyticsTimeSeriesResponseUnmarshal(t *testing.T) {
	c := is.New(t)

	jsonData := `{
		"data": [
			{"status": "default", "queries": [100, 150, 200]}
		],
		"meta": {
			"pagination": {"cursor": null},
			"series": {
				"times": ["2024-01-01T00:00:00Z", "2024-01-01T01:00:00Z", "2024-01-01T02:00:00Z"],
				"interval": 3600
			}
		}
	}`

	var resp analyticsTimeSeriesResponse
	err := json.Unmarshal([]byte(jsonData), &resp)
	c.NoErr(err)

	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].ID, "default")
	c.Equal(len(resp.Data[0].Queries), 3)
	c.Equal(resp.Data[0].Queries[0], 100)
	c.Equal(resp.Meta.Series.Interval, 3600)
	c.Equal(len(resp.Meta.Series.Times), 3)
}

func TestAnalyticsGetStatus(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/status")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"status": "default", "queries": 1000},
				{"status": "blocked", "queries": 50},
				{"status": "allowed", "queries": 25}
			],
			"meta": {"pagination": {"cursor": null}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	resp, err := client.Analytics.GetStatus(ctx, &GetAnalyticsRequest{
		ProfileID: "abc123",
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 3)
	c.Equal(resp.Data[0].ID, "default")
	c.Equal(resp.Data[0].Queries, 1000)
	c.Equal(resp.Data[2].ID, "allowed")
}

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

func TestAnalyticsGetStatusSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/status;series")
		c.Equal(r.URL.Query().Get("interval"), "1h")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"status": "default", "queries": [100, 150, 200]},
				{"status": "blocked", "queries": [10, 15, 20]}
			],
			"meta": {
				"pagination": {"cursor": ""},
				"series": {
					"times": ["2024-01-01T00:00:00Z", "2024-01-01T01:00:00Z", "2024-01-01T02:00:00Z"],
					"interval": 3600
				}
			}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	resp, err := client.Analytics.GetStatusSeries(ctx, &GetAnalyticsTimeSeriesRequest{
		ProfileID: "abc123",
		Options: &AnalyticsTimeSeriesOptions{
			Interval: "1h",
		},
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].ID, "default")
	c.Equal(len(resp.Data[0].Queries), 3)
	c.Equal(resp.Series.Interval, 3600)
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
	c.Equal(resp.Data[0].ID, "example.com")
	c.Equal(resp.Data[0].Root, "") // the API omits root when the domain is itself a root
	c.Equal(resp.Data[1].ID, "www.example.org")
	c.Equal(resp.Data[1].Root, "example.org")
	c.Equal(resp.Data[2].Tracker, "facebook")
}

// The live API has no domains;series endpoint; GetDomainsSeries is deprecated
// and surfaces the 404 as a not-found error.
func TestAnalyticsGetDomainsSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/domains;series")

		w.WriteHeader(http.StatusNotFound)
		_, err := w.Write([]byte(`{"errors":[{"code":"notFound"}]}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	_, err = client.Analytics.GetDomainsSeries(context.Background(), &GetAnalyticsDomainsTimeSeriesRequest{
		ProfileID: "abc123",
	})
	c.True(IsNotFound(err))
}

func TestAnalyticsGetDevices(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/devices")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"id": "device-1", "name": "iPhone", "queries": 500},
				{"id": "device-2", "name": "MacBook", "queries": 300}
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
	resp, err := client.Analytics.GetDevices(ctx, &GetAnalyticsRequest{
		ProfileID: "abc123",
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].Name, "iPhone")
}

func TestAnalyticsGetDevicesSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/devices;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"id": "device-1", "name": "iPhone", "queries": [100, 200]}],
			"meta": {
				"pagination": {"cursor": ""},
				"series": {"times": ["2024-01-01T00:00:00Z"], "interval": 3600}
			}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	resp, err := client.Analytics.GetDevicesSeries(ctx, &GetAnalyticsTimeSeriesRequest{
		ProfileID: "abc123",
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
}

func TestAnalyticsGetDestinations(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/destinations")
		c.Equal(r.URL.Query().Get("type"), "countries")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"code": "US", "name": "United States", "domains": ["www.apple.com", "itunes.apple.com"], "queries": 5000},
				{"code": "DE", "name": "Germany", "domains": ["www.example.de"], "queries": 1000}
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
	resp, err := client.Analytics.GetDestinations(ctx, &GetAnalyticsDestinationsRequest{
		ProfileID: "abc123",
		Type:      "countries",
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].ID, "US")
	c.Equal(resp.Data[0].Name, "United States")
}

func TestAnalyticsGetDestinationsGAFAM(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Query().Get("type"), "gafam")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"company": "others", "queries": 478732},
				{"company": "apple", "queries": 284832}
			],
			"meta": {"pagination": {"cursor": null}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetDestinations(context.Background(), &GetAnalyticsDestinationsRequest{
		ProfileID: "abc123",
		Type:      DestinationGAFAM,
	})
	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].ID, "others")
	c.Equal(resp.Data[1].ID, "apple")
	c.Equal(resp.Data[1].Name, "") // gafam rows carry no name
}

func TestAnalyticsGetDestinationsSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/destinations;series")
		c.Equal(r.URL.Query().Get("type"), "gafam")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"company": "google", "queries": [100, 200]}],
			"meta": {
				"pagination": {"cursor": ""},
				"series": {"times": ["2024-01-01T00:00:00Z"], "interval": 3600}
			}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	resp, err := client.Analytics.GetDestinationsSeries(ctx, &GetAnalyticsDestinationsTimeSeriesRequest{
		ProfileID: "abc123",
		Type:      "gafam",
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].ID, "google")
}

func TestAnalyticsGetDestinationsSeriesCountries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Country series rows carry no "domains".
		resp := `{
			"data": [{"code": "US", "name": "United States", "queries": [100, 200]}],
			"meta": {
				"pagination": {"cursor": null},
				"series": {"times": ["2024-01-01T00:00:00Z", "2024-01-01T01:00:00Z"], "interval": 3600}
			}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetDestinationsSeries(context.Background(), &GetAnalyticsDestinationsTimeSeriesRequest{
		ProfileID: "abc123",
		Type:      DestinationCountries,
	})
	c.NoErr(err)
	c.Equal(resp.Data[0].ID, "US")
	c.Equal(resp.Data[0].Name, "United States")
	c.Equal(resp.Data[0].Queries, []int{100, 200})
}

func TestAnalyticsGetQueryTypes(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/queryTypes")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"type": 1, "name": "A", "queries": 5000},
				{"type": 28, "name": "AAAA", "queries": 3000}
			],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetQueryTypes(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].ID, "1") // the numeric DNS type, as a string
	c.Equal(resp.Data[1].ID, "28")
	c.Equal(resp.Data[1].Name, "AAAA")
}

func TestAnalyticsGetQueryTypesSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/queryTypes;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"type": 1, "name": "A", "queries": [100, 200]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetQueryTypesSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].ID, "1")
	c.Equal(resp.Data[0].Name, "A")
	c.Equal(resp.Series.Interval, 3600)
}

func TestAnalyticsGetReasons(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/reasons")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"id": "blocklist:nextdns-recommended", "name": "NextDNS Ads & Trackers Blocklist", "queries": 5000}
			],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetReasons(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].ID, "blocklist:nextdns-recommended")
}

func TestAnalyticsGetReasonsSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/reasons;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"id": "blocklist:nextdns-recommended", "name": "NextDNS Ads & Trackers Blocklist", "queries": [100, 200]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetReasonsSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Series.Interval, 3600)
}

func TestAnalyticsGetIPs(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/ips")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{
				"ip": "192.0.2.1",
				"network": {"cellular": false, "vpn": false, "isp": "Example ISP", "asn": 64496},
				"geo": {"latitude": 48.8998, "longitude": 2.703, "countryCode": "FR", "country": "France", "city": "Gagny"},
				"queries": 1000
			}],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetIPs(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].ID, "192.0.2.1")
}

func TestAnalyticsGetIPsSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/ips;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"ip": "192.0.2.1", "queries": [50, 100]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Analytics.GetIPsSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].ID, "192.0.2.1")
	c.Equal(resp.Series.Interval, 3600)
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

func TestAnalyticsGetDNSSEC(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/dnssec")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"validated": true, "queries": 1000},
				{"validated": false, "queries": 200}
			],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetDNSSEC(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].Validated, true)
	c.Equal(resp.Data[0].Queries, 1000)
}

func TestAnalyticsGetDNSSECSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/dnssec;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"validated": true, "queries": [100, 200]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetDNSSECSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Validated, true)
}

func TestAnalyticsGetEncryption(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/encryption")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"encrypted": true, "queries": 1500},
				{"encrypted": false, "queries": 300}
			],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetEncryption(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].Encrypted, true)
	c.Equal(resp.Data[0].Queries, 1500)
}

func TestAnalyticsGetEncryptionSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/encryption;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"encrypted": true, "queries": [100, 200]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetEncryptionSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Encrypted, true)
}

func TestAnalyticsGetIPVersions(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/ipVersions")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{"version": 4, "queries": 1200},
				{"version": 6, "queries": 400}
			],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetIPVersions(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 2)
	c.Equal(resp.Data[0].Version, 4)
	c.Equal(resp.Data[0].Queries, 1200)
}

func TestAnalyticsGetIPVersionsSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/ipVersions;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"version": 4, "queries": [100, 200]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetIPVersionsSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Version, 4)
}

func TestAnalyticsGetProtocols(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/protocols")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"protocol": "DNS-over-HTTPS", "queries": 5000}],
			"meta": {"pagination": {"cursor": ""}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetProtocols(context.Background(), &GetAnalyticsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Protocol, ProtocolDoH)
}

func TestAnalyticsGetProtocolsSeries(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/analytics/protocols;series")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [{"protocol": "DNS-over-HTTPS", "queries": [100, 200]}],
			"meta": {"pagination": {"cursor": ""}, "series": {"times": [], "interval": 3600}}
		}`
		_, _ = w.Write([]byte(resp))
	}))
	defer ts.Close()

	client, _ := New("k", WithBaseURL(ts.URL))
	resp, err := client.Analytics.GetProtocolsSeries(context.Background(), &GetAnalyticsTimeSeriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Protocol, ProtocolDoH)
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
	c.Equal(resp.Data[0].ID, "app-measurement.com")
}

// AnalyticsEntry must not carry its own UnmarshalJSON: a promoted method would
// take over decoding of any caller struct that embeds it.
func TestAnalyticsEntryEmbeddableInCallerStruct(t *testing.T) {
	c := is.New(t)

	var row struct {
		AnalyticsEntry
		Extra string `json:"extra"`
	}
	c.NoErr(json.Unmarshal([]byte(`{"id":"blocklist:nextdns-recommended","queries":1,"extra":"hello"}`), &row))
	c.Equal(row.Extra, "hello")
	c.Equal(row.ID, "blocklist:nextdns-recommended")

	var series struct {
		AnalyticsTimeSeriesEntry
		Extra string `json:"extra"`
	}
	c.NoErr(json.Unmarshal([]byte(`{"id":"blocklist:nextdns-recommended","queries":[1],"extra":"hello"}`), &series))
	c.Equal(series.Extra, "hello")
}

// A string-valued "type" (not sent by any family today; queryTypes sends an
// int) must not fail the whole response.
func TestAnalyticsRowsTolerateStringType(t *testing.T) {
	c := is.New(t)

	var resp analyticsResponse
	c.NoErr(json.Unmarshal([]byte(`{"data":[{"id":"8TD1G","name":"Laptop","type":"computer","queries":3},{"type":"28","name":"AAAA","queries":2}]}`), &resp))
	c.Equal(resp.Data[0].ID, "8TD1G") // an id the API sends wins
	c.Equal(resp.Data[1].ID, "28")
}

func TestAnalyticsRowsKeepEmptyAndNullData(t *testing.T) {
	c := is.New(t)

	var empty, null analyticsResponse
	c.NoErr(json.Unmarshal([]byte(`{"data":[],"meta":{"pagination":{"cursor":null}}}`), &empty))
	c.NoErr(json.Unmarshal([]byte(`{"data":null}`), &null))
	c.True(empty.Data != nil) // [] stays an empty slice, as before
	c.Equal(len(empty.Data), 0)
	c.True(null.Data == nil)
}

func FuzzAnalyticsRows(f *testing.F) {
	for _, seed := range []string{
		`[{"status":"default","queries":1}]`,
		`[{"domain":"www.example.org","root":"example.org","tracker":"facebook","queries":3}]`,
		`[{"type":28,"name":"AAAA","queries":2}]`,
		`[{"code":"US","name":"United States","domains":["www.apple.com"],"queries":5}]`,
		`[{"company":"apple","queries":4}]`,
		`[{"id":"8TD1G","name":"Laptop","queries":[1,2]}]`,
		`[null]`, `null`, `[]`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		var rows analyticsRows
		var series analyticsSeriesRows
		if rows.UnmarshalJSON(b) == nil && json.Valid(b) && len(rows) > 0 && b[0] != '[' {
			t.Fatalf("decoded %d rows from a non-array body %q", len(rows), b)
		}
		_ = series.UnmarshalJSON(b) // must not panic
	})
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
			AnalyticsOptions: AnalyticsOptions{From: TimeAgo(7 * 24 * time.Hour), Limit: 2},
			Interval:         "1d",
			Alignment:        AlignmentClock,
			Partials:         PartialsAll,
			Timezone:         "Europe/Paris",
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
