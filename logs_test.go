package nextdns

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestLogEntryUnmarshal(t *testing.T) {
	c := is.New(t)

	jsonData := `{
		"timestamp": "2024-01-15T10:30:00.000Z",
		"domain": "example.com",
		"root": "example.com",
		"tracker": "tracker-id",
		"encrypted": true,
		"protocol": "DNS-over-HTTPS",
		"clientIp": "192.168.1.100",
		"client": "client-name",
		"device": {
			"id": "device-1",
			"name": "iPhone",
			"model": "iPhone 15 Pro"
		},
		"status": "blocked",
		"reasons": [
			{"id": "reason-1", "name": "Tracker blocked"}
		]
	}`

	var entry LogEntry
	err := json.Unmarshal([]byte(jsonData), &entry)
	c.NoErr(err)

	c.Equal(entry.Domain, "example.com")
	c.Equal(entry.Root, "example.com")
	c.Equal(entry.Tracker, "tracker-id")
	c.Equal(entry.Encrypted, true)
	c.Equal(entry.Protocol, ProtocolDoH)
	c.Equal(entry.ClientIP, "192.168.1.100")
	c.Equal(entry.Client, "client-name")
	c.Equal(entry.Status, StatusBlocked)
	c.True(entry.Device != nil)
	c.Equal(entry.Device.ID, "device-1")
	c.Equal(entry.Device.Name, "iPhone")
	c.Equal(entry.Device.Model, "iPhone 15 Pro")
	c.Equal(len(entry.Reasons), 1)
	c.Equal(entry.Reasons[0].ID, "reason-1")
	c.Equal(entry.Reasons[0].Name, "Tracker blocked")
}

func TestLogsResponseUnmarshal(t *testing.T) {
	c := is.New(t)

	jsonData := `{
		"data": [
			{
				"timestamp": "2024-01-15T10:30:00.000Z",
				"domain": "example.com",
				"root": "example.com",
				"encrypted": false,
				"protocol": "UDP",
				"clientIp": "10.0.0.1",
				"status": "default"
			}
		],
		"meta": {
			"pagination": {"cursor": "abc123"},
			"stream": {"id": "stream-456"}
		}
	}`

	var resp logsResponse
	err := json.Unmarshal([]byte(jsonData), &resp)
	c.NoErr(err)

	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Domain, "example.com")
	c.Equal(resp.Meta.Pagination.Cursor, "abc123")
	c.Equal(resp.Meta.Stream.ID, "stream-456")
}

func TestLogsGet(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123/logs")

		w.WriteHeader(http.StatusOK)
		resp := `{
			"data": [
				{
					"timestamp": "2024-01-15T10:30:00.000Z",
					"domain": "example.com",
					"root": "example.com",
					"encrypted": true,
					"protocol": "DNS-over-HTTPS",
					"clientIp": "192.168.1.100",
					"status": "default"
				}
			],
			"meta": {
				"pagination": {"cursor": "next123"},
				"stream": {"id": "stream456"}
			}
		}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	resp, err := client.Logs.Get(ctx, &GetLogsRequest{
		ProfileID: "abc123",
	})

	c.NoErr(err)
	c.Equal(len(resp.Data), 1)
	c.Equal(resp.Data[0].Domain, "example.com")
	c.Equal(resp.Data[0].Status, StatusDefault)
	c.Equal(resp.Pagination.Cursor, "next123")
	c.Equal(resp.Stream.ID, "stream456")
}

func TestLogsGetWithOptions(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123/logs")
		c.Equal(r.URL.Query().Get("from"), "-24h")
		c.Equal(r.URL.Query().Get("status"), "blocked")
		c.Equal(r.URL.Query().Get("limit"), "50")
		c.Equal(r.URL.Query().Get("search"), "example")
		c.Equal(r.URL.Query().Get("raw"), "1")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": [], "meta": {"pagination": {"cursor": ""}, "stream": {"id": ""}}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	_, err = client.Logs.Get(ctx, &GetLogsRequest{
		ProfileID: "abc123",
		Options: &LogsQueryOptions{
			From:   "-24h",
			Status: "blocked",
			Limit:  50,
			Search: "example",
			Raw:    true,
		},
	})

	c.NoErr(err)
}

func TestLogsClear(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/logs")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	err = client.Logs.Clear(ctx, &ClearLogsRequest{
		ProfileID: "abc123",
	})

	c.NoErr(err)
}

func TestLogsDownload(t *testing.T) {
	c := is.New(t)

	// File server simulating the redirect target.
	fileTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("timestamp,domain\n2024-01-01T00:00:00Z,example.com\n"))
	}))
	defer fileTS.Close()

	// API server returning a 302 to the file server.
	apiTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/logs/download")
		http.Redirect(w, r, fileTS.URL+"/file.csv", http.StatusFound)
	}))
	defer apiTS.Close()

	client, err := New("k", WithBaseURL(apiTS.URL))
	c.NoErr(err)

	body, err := client.Logs.Download(t.Context(), &DownloadLogsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	defer func() { _ = body.Close() }()

	data, err := io.ReadAll(body)
	c.NoErr(err)
	c.True(strings.Contains(string(data), "example.com"))
}

func TestLogsDownloadURL(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/logs/download")
		c.Equal(r.URL.Query().Get("redirect"), "0")

		w.WriteHeader(http.StatusOK)
		// Live shape: the URL is wrapped in "data" like every other response.
		_, _ = w.Write([]byte(`{"data":{"url":"https://api.nextdns.io/logs/abc123/token"}}`))
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Logs.DownloadURL(t.Context(), &DownloadLogsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(resp.URL, "https://api.nextdns.io/logs/abc123/token")
}

func TestLogsStream(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/logs/stream")
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)

		// Two SSE events.
		_, _ = w.Write([]byte("id: 64v32d9r6rwkcctg6cu30\n"))
		_, _ = w.Write([]byte(`data: {"timestamp":"2024-01-01T00:00:00Z","domain":"example.com","root":"example.com","encrypted":true,"protocol":"DNS-over-HTTPS","clientIp":"203.0.113.1","status":"default"}`))
		_, _ = w.Write([]byte("\n\n"))
		flusher.Flush()

		_, _ = w.Write([]byte("id: 64v32d9r6rwkcctg6cu31\n"))
		_, _ = w.Write([]byte(`data: {"timestamp":"2024-01-01T00:00:01Z","domain":"test.com","root":"test.com","encrypted":true,"protocol":"DNS-over-HTTPS","clientIp":"203.0.113.1","status":"blocked"}`))
		_, _ = w.Write([]byte("\n\n"))
		flusher.Flush()
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var got []*LogEntry
	for entry, err := range client.Logs.Stream(ctx, &StreamLogsRequest{ProfileID: "abc123"}) {
		if err != nil {
			break // EOF
		}
		got = append(got, entry)
		if len(got) == 2 {
			break
		}
	}

	c.Equal(len(got), 2)
	c.Equal(got[0].Domain, "example.com")
	c.Equal(got[1].Status, StatusBlocked)
}

func TestLogsDownloadReturnsTypedErrorOn429(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"errors":[{"code":"rate_limited"}]}`))
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	_, err = client.Logs.Download(t.Context(), &DownloadLogsRequest{ProfileID: "abc"})
	c.True(err != nil)

	_, ok := errors.AsType[*Error](err)
	c.True(ok) // typed; not a bare fmt.Errorf
}

func TestLogsStreamAcceptsNoSpaceDataVariant(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)

		// "data:" with NO space — spec-compliant per HTML5 §9.2.6.
		_, _ = w.Write([]byte(`data:{"domain":"example.com","status":"default"}`))
		_, _ = w.Write([]byte("\n\n"))
		flusher.Flush()
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	var got []*LogEntry
	for entry, err := range client.Logs.Stream(t.Context(), &StreamLogsRequest{ProfileID: "abc"}) {
		if err != nil {
			break
		}
		got = append(got, entry)
		if len(got) == 1 {
			break
		}
	}

	c.Equal(len(got), 1)
	c.Equal(got[0].Domain, "example.com")
}

func TestLogsStreamExposesEventID(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)

		_, _ = w.Write([]byte("id: evt-001\ndata: {\"domain\":\"a.com\"}\n\n"))
		flusher.Flush()
		_, _ = w.Write([]byte("id: evt-002\ndata: {\"domain\":\"b.com\"}\n\n"))
		flusher.Flush()
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	var got []*LogEntry
	for entry, err := range client.Logs.Stream(t.Context(), &StreamLogsRequest{ProfileID: "abc"}) {
		if err != nil {
			break
		}
		got = append(got, entry)
		if len(got) == 2 {
			break
		}
	}

	c.Equal(got[0].ID, "evt-001")
	c.Equal(got[1].ID, "evt-002")
}

func TestLogsStreamRequestErrors(t *testing.T) {
	const prefix = "GET /profiles/abc/logs/stream: "

	t.Run("status_429", func(t *testing.T) {
		c := is.New(t)

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"errors":[{"code":"rate_limited"}]}`))
		}))
		defer ts.Close()
		client, err := New("k", WithBaseURL(ts.URL))
		c.NoErr(err)

		var streamErr error
		for _, err := range client.Logs.Stream(t.Context(), &StreamLogsRequest{ProfileID: "abc"}) {
			streamErr = err
			break
		}
		_, ok := errors.AsType[*Error](streamErr)
		c.True(ok)
		c.True(strings.Contains(streamErr.Error(), prefix)) //nolint:tricorder // errstrcmp: the method and path in the text are the contract
	})

	t.Run("closed_server", func(t *testing.T) {
		c := is.New(t)

		ts := httptest.NewServer(http.NotFoundHandler())
		client, err := New("k", WithBaseURL(ts.URL))
		c.NoErr(err)
		ts.Close()

		var streamErr error
		for _, err := range client.Logs.Stream(t.Context(), &StreamLogsRequest{ProfileID: "abc"}) {
			streamErr = err
			break
		}
		c.True(streamErr != nil)
		c.True(strings.Contains(streamErr.Error(), prefix))     //nolint:tricorder // errstrcmp: the method and path in the text are the contract
		c.True(!strings.Contains(streamErr.Error(), "http://")) //nolint:tricorder // errstrcmp: the URL's absence from the text is the contract
	})
}

// The live /logs/stream sends no response headers until the first event, so a
// quiet profile can stay silent for longer than the transport's
// ResponseHeaderTimeout (10 s in the SDK default). Stream must not apply it,
// and must not change the caller's transport.
func TestLogsStreamIgnoresResponseHeaderTimeout(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Header.Get("X-Api-Key"), "test-key")
		time.Sleep(300 * time.Millisecond) // no headers until the first event
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("id: 64v32d9r6rwkcctg6cu38\ndata: {\"timestamp\":\"2026-11-28T01:00:00.000Z\",\"domain\":\"example.com\",\"root\":\"example.com\",\"encrypted\":true,\"protocol\":\"DNS-over-HTTPS\",\"device\":{\"id\":\"8TD1G\",\"name\":\"Laptop\"},\"status\":\"blocked\",\"reasons\":[]}\n\n"))
	}))
	defer ts.Close()

	transport := &http.Transport{ResponseHeaderTimeout: 50 * time.Millisecond}
	client, err := New("test-key",
		WithBaseURL(ts.URL),
		WithHTTPClient(&http.Client{Transport: transport}),
	)
	c.NoErr(err)

	var got []*LogEntry
	for entry, err := range client.Logs.Stream(t.Context(), &StreamLogsRequest{ProfileID: "abc"}) {
		c.NoErr(err) // a clean close ends the stream without an error
		got = append(got, entry)
	}

	c.Equal(len(got), 1)
	c.Equal(got[0].Domain, "example.com")
	c.Equal(transport.ResponseHeaderTimeout, 50*time.Millisecond) // caller's transport untouched
}

// With raw=1 the API adds the query type and DNSSEC status to every row.
func TestLogsGetRawDecodesTypeAndDNSSEC(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Query().Get("raw"), "1")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"data":[
			{"timestamp":"2026-11-28T01:00:00.000Z","domain":"www.example.com","root":"example.com","type":"HTTPS","dnssec":false,"encrypted":true,"protocol":"DNS-over-HTTPS","device":{"id":"8TD1G","name":"Laptop"},"status":"default","reasons":[]},
			{"timestamp":"2026-11-28T00:59:59.000Z","domain":"www.example.com","root":"example.com","type":"AAAA","dnssec":true,"encrypted":true,"protocol":"DNS-over-HTTPS","device":{"id":"8TD1G","name":"Laptop"},"status":"default","reasons":[]}
		],"meta":{"pagination":{"cursor":null},"stream":{"id":"64v32d9r6rwkcctg6cu38"}}}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	resp, err := client.Logs.Get(t.Context(), &GetLogsRequest{ProfileID: "abc", Options: &LogsQueryOptions{Raw: true}})
	c.NoErr(err)
	c.Equal(resp.Data[0].Type, "HTTPS")
	c.Equal(resp.Data[0].DNSSEC, false)
	c.Equal(resp.Data[1].Type, "AAAA")
	c.Equal(resp.Data[1].DNSSEC, true)
}

func TestLogsStreamSendsFilters(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		c.Equal(q.Get("status"), "blocked")
		c.Equal(q.Get("search"), "example")
		c.Equal(q.Get("raw"), "1")
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("id: 64v32d9r6rwkcctg6cu39\ndata: {\"timestamp\":\"2026-11-28T01:00:00.000Z\",\"domain\":\"ads.example.com\",\"root\":\"example.com\",\"type\":\"A\",\"dnssec\":false,\"encrypted\":true,\"protocol\":\"DNS-over-HTTPS\",\"device\":{\"id\":\"8TD1G\",\"name\":\"Laptop\"},\"status\":\"blocked\",\"reasons\":[{\"id\":\"blocklist:nextdns-recommended\",\"name\":\"NextDNS Ads & Trackers Blocklist\"}]}\n\n"))
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	var got []*LogEntry
	for entry, err := range client.Logs.Stream(t.Context(), &StreamLogsRequest{
		ProfileID: "abc",
		Status:    StatusBlocked,
		Search:    "example",
		Raw:       true,
	}) {
		if err != nil {
			break
		}
		got = append(got, entry)
	}
	c.Equal(len(got), 1)
	c.Equal(got[0].Status, StatusBlocked)
	c.Equal(got[0].Type, "A")
}

type passthroughRoundTripper struct{}

func (passthroughRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("unused")
}

func TestStreamTransport(t *testing.T) {
	defaultClient, err := New("k")
	if err != nil {
		t.Fatal(err)
	}
	var custom passthroughRoundTripper
	tests := []struct {
		name string
		rt   http.RoundTripper
	}{
		{"SDK_default_behind_the_API_key_wrapper", defaultClient.client.Transport},
		{"bare_SDK_default_transport", defaultHTTPClient().Transport},
		{"caller_transport", &http.Transport{ResponseHeaderTimeout: time.Second}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)

			got := streamTransport(tt.rt)
			inner, orig := got, tt.rt
			if a, ok := got.(*authTransport); ok {
				c.Equal(a.apiKey.Expose(), "k") // the key wrapper is kept
				wrapped, ok := tt.rt.(*authTransport)
				c.True(ok)
				inner, orig = a.rt, wrapped.rt
			}
			tr, ok := inner.(*http.Transport)
			c.True(ok)
			c.True(tr != orig) // a clone, never the shared transport
			c.Equal(tr.ResponseHeaderTimeout, time.Duration(0))
			c.True(tr.DisableKeepAlives)
			origTr, ok := orig.(*http.Transport)
			c.True(ok)
			c.True(origTr.ResponseHeaderTimeout != 0) // original untouched
		})
	}

	t.Run("other_RoundTrippers_pass_through", func(t *testing.T) {
		c := is.New(t)
		c.Equal(streamTransport(custom), http.RoundTripper(custom))
	})
}

// downloadServer serves /profiles/abc123/logs/download as a 302 to
// /logs/abc123/SECRETTOKEN, which target handles.
func downloadServer(t *testing.T, target http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /profiles/abc123/logs/download", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/logs/abc123/SECRETTOKEN", http.StatusFound)
	})
	mux.HandleFunc("GET /logs/abc123/SECRETTOKEN", target)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func debugLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})), &buf
}

func TestDownloadRedirectFailureHidesToken(t *testing.T) {
	c := is.New(t)

	ts := downloadServer(t, func(w http.ResponseWriter, _ *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("ResponseWriter is not an http.Hijacker")
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		_ = conn.Close() // drop the connection without a response
	})
	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	_, err = client.Logs.Download(t.Context(), &DownloadLogsRequest{ProfileID: "abc123"})
	c.True(err != nil)
	c.True(strings.Contains(err.Error(), "GET /profiles/abc123/logs/download")) //nolint:tricorder // errstrcmp: the method and path in the text are the contract
	c.True(!strings.Contains(err.Error(), "SECRETTOKEN"))                       //nolint:tricorder // errstrcmp: the token's absence from the text is the contract
}

func TestDownloadURLDebugLogRedactsBody(t *testing.T) {
	c := is.New(t)

	const tokenURL = "https://api.nextdns.io/logs/abc123/SECRETTOKEN"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"url":"` + tokenURL + `"}}`))
	}))
	defer ts.Close()
	logger, buf := debugLogger()
	client, err := New("k", WithBaseURL(ts.URL), WithLogger(logger))
	c.NoErr(err)

	res, err := client.Logs.DownloadURL(t.Context(), &DownloadLogsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(res.URL, tokenURL)
	c.True(!strings.Contains(buf.String(), "SECRETTOKEN"))
}

func TestDownloadDebugLogOmitsLocation(t *testing.T) {
	c := is.New(t)

	ts := downloadServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		_, _ = w.Write([]byte("a,b\n"))
	})
	logger, buf := debugLogger()
	client, err := New("k", WithBaseURL(ts.URL), WithLogger(logger))
	c.NoErr(err)

	body, err := client.Logs.Download(t.Context(), &DownloadLogsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	defer func() { _ = body.Close() }()
	got, err := io.ReadAll(body)
	c.NoErr(err)
	c.Equal(string(got), "a,b\n")
	c.True(!strings.Contains(buf.String(), "SECRETTOKEN"))
}

type sseEvent struct{ id, data string }

func TestReadSSE(t *testing.T) {
	tests := []struct {
		name  string
		give  string
		limit int // emit returns false once it has seen limit events; 0 means never
		want  []sseEvent
		err   error
	}{
		{"one_event", "id: a\ndata: {\"x\":1}\n\n", 0, []sseEvent{{"a", `{"x":1}`}}, nil},
		{"multi_line_data", "data: 1\ndata: 2\n\n", 0, []sseEvent{{"", "1\n2"}}, nil},
		{"comment_ignored", ": comment\n", 0, nil, nil},
		{"id_retained", "id: a\ndata: 1\n\ndata: 2\n\n", 0, []sseEvent{{"a", "1"}, {"a", "2"}}, nil},
		{"unterminated_event_dropped", "data: 1\n", 0, nil, nil},
		{"emit_stops", "data: 1\n\ndata: 2\n\n", 1, []sseEvent{{"", "1"}}, nil},
		{"line_too_long", "data: " + strings.Repeat("x", 1<<20) + "\n\n", 0, nil, bufio.ErrTooLong},
		{"event_data_too_long", strings.Repeat("data: "+strings.Repeat("x", 1<<19)+"\n", 3), 0, nil, bufio.ErrTooLong}, // each line fits; the event does not
		{"event_data_at_limit", strings.Repeat("data: "+strings.Repeat("x", 1<<19-1)+"\n", 2) + "\n", 0, []sseEvent{{"", strings.Repeat("x", 1<<19-1) + "\n" + strings.Repeat("x", 1<<19-1)}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			var got []sseEvent
			err := readSSE(strings.NewReader(tt.give), func(id, data string) bool {
				got = append(got, sseEvent{id, data})
				return tt.limit == 0 || len(got) < tt.limit
			})
			c.True(errors.Is(err, tt.err))
			c.Equal(got, tt.want)
		})
	}
}

const streamEvent = `data: {"timestamp":"2026-11-28T01:00:00.000Z","domain":"example.com","root":"example.com","encrypted":true,"protocol":"DNS-over-HTTPS","status":"default"}` + "\n\n"

// streamItems collects every pair Stream yields; cancel, when set, runs after
// the first entry.
func streamItems(ctx context.Context, t *testing.T, url string, cancel context.CancelFunc) ([]*LogEntry, []error) {
	t.Helper()
	client, err := New("k", WithBaseURL(url))
	if err != nil {
		t.Fatal(err)
	}
	var entries []*LogEntry
	var errs []error
	for entry, err := range client.Logs.Stream(ctx, &StreamLogsRequest{ProfileID: "abc123"}) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		entries = append(entries, entry)
		if cancel != nil {
			cancel()
		}
	}
	return entries, errs
}

func TestStreamEndStates(t *testing.T) {
	t.Run("clean_close", func(t *testing.T) {
		c := is.New(t)
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("id: a\n" + streamEvent + "id: b\n" + streamEvent))
		}))
		defer ts.Close()

		entries, errs := streamItems(t.Context(), t, ts.URL, nil)
		c.Equal(len(entries), 2)
		c.Equal(len(errs), 0)
	})

	t.Run("unterminated_final_event", func(t *testing.T) {
		c := is.New(t)
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(streamEvent + `data: {"domain":"dropped.example.com"}` + "\n"))
		}))
		defer ts.Close()

		entries, errs := streamItems(t.Context(), t, ts.URL, nil)
		c.Equal(len(entries), 1)
		c.Equal(len(errs), 0)
	})

	t.Run("cancelled", func(t *testing.T) {
		c := is.New(t)
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(streamEvent))
			_ = http.NewResponseController(w).Flush()
			<-r.Context().Done() // hold the connection open
		}))
		defer ts.Close()

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		entries, errs := streamItems(ctx, t, ts.URL, cancel)
		c.Equal(len(entries), 1)
		c.Equal(len(errs), 1)
		c.True(errors.Is(errs[0], context.Canceled))
		c.True(strings.HasPrefix(errs[0].Error(), "stream logs: ")) //nolint:tricorder // errstrcmp: the operation prefix is the contract
	})
}

func FuzzReadSSE(f *testing.F) {
	f.Add([]byte("id: a\ndata: {\"x\":1}\n\nid: b\ndata: {\"x\":2}\n\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		_ = readSSE(bytes.NewReader(b), func(id, _ string) bool {
			if strings.Contains(id, "\n") {
				t.Errorf("readSSE emitted id %q, want no newline", id)
			}
			return true
		})
	})
}
