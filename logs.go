package nextdns

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// logsAPIPath is the HTTP path for the logs API.
const logsAPIPath = "logs"

// LogDevice represents device information in a log entry.
type LogDevice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Model string `json:"model,omitempty"`
}

// LogReason represents a block/allow reason.
type LogReason struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LogEntry represents a single DNS query log entry.
type LogEntry struct {
	ID        string      `json:"-"` // SSE event id; populated by Stream only.
	Timestamp time.Time   `json:"timestamp"`
	Domain    string      `json:"domain"`
	Root      string      `json:"root"`
	Tracker   string      `json:"tracker,omitempty"`
	Encrypted bool        `json:"encrypted"`
	Protocol  DNSProtocol `json:"protocol"`
	ClientIP  string      `json:"clientIp"`
	Client    string      `json:"client,omitempty"`
	Device    *LogDevice  `json:"device,omitempty"`
	Status    LogStatus   `json:"status"`
	Reasons   []LogReason `json:"reasons,omitempty"`

	// Type (e.g. "A", "AAAA", "HTTPS") and DNSSEC are sent only for raw
	// queries (LogsQueryOptions.Raw, StreamLogsRequest.Raw); otherwise they
	// are empty and false.
	Type   string `json:"type,omitempty"`
	DNSSEC bool   `json:"dnssec,omitzero"`
}

// LogsQueryOptions contains parameters for querying logs.
type LogsQueryOptions struct {
	From   TimeRef   // Start of the range; empty means the API default
	To     TimeRef   // End of the range; empty means now
	Sort   SortOrder // "asc" or "desc" (default: "desc")
	Limit  int       // Results per page (10-1000, default 100)
	Cursor string    // Pagination cursor
	Device string    // Filter by device ID
	Status LogStatus // Filter: "default", "error", "blocked", "allowed"
	Search string    // Domain search (partial matching supported)
	Raw    bool      // When true, return all DNS queries (raw=1). Default returns navigational queries (A/AAAA/HTTPS) deduplicated.
}

// LogsPagination contains cursor for pagination.
type LogsPagination struct {
	Cursor string `json:"cursor"`
}

// LogsStreamInfo contains stream ID for stitching with real-time streaming.
type LogsStreamInfo struct {
	ID string `json:"id"`
}

// logsResponse is the internal response wrapper.
type logsResponse struct {
	Data []*LogEntry `json:"data"`
	Meta struct {
		Pagination LogsPagination `json:"pagination"`
		Stream     LogsStreamInfo `json:"stream"`
	} `json:"meta"`
}

// LogsResponse contains log entries with pagination info.
type LogsResponse struct {
	Data       []*LogEntry
	Pagination LogsPagination
	Stream     LogsStreamInfo
}

// Request types for logs endpoints

// GetLogsRequest is used for querying logs.
type GetLogsRequest struct {
	ProfileID string
	Options   *LogsQueryOptions
}

// ClearLogsRequest is used for clearing logs.
type ClearLogsRequest struct {
	ProfileID string
}

// DownloadLogsRequest encapsulates a request to /logs/download.
type DownloadLogsRequest struct {
	ProfileID string
}

// DownloadLogsURLResponse holds the URL returned when downloading via redirect=0.
type DownloadLogsURLResponse struct {
	URL string `json:"url"`
}

// StreamLogsRequest encapsulates a request to /logs/stream.
type StreamLogsRequest struct {
	ProfileID string
	Device    string    // optional device filter
	LastID    string    // optional; resume from this SSE event id
	Status    LogStatus // optional status filter
	Search    string    // optional domain search (partial matching supported)
	Raw       bool      // when true, stream all DNS queries (raw=1), as LogsQueryOptions.Raw
}

// LogsService provides access to NextDNS query logs.
type LogsService struct {
	client *Client
}

// buildLogsQuery converts LogsQueryOptions to url.Values.
func buildLogsQuery(opts *LogsQueryOptions) url.Values {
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
	if opts.Sort != "" {
		query.Set("sort", string(opts.Sort))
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
	if opts.Status != "" {
		query.Set("status", string(opts.Status))
	}
	if opts.Search != "" {
		query.Set("search", opts.Search)
	}
	if opts.Raw {
		query.Set("raw", "1")
	}
	return query
}

func logsPath(profileID string) string {
	return fmt.Sprintf("%s/%s", profileAPIPath(profileID), logsAPIPath)
}

// Get queries DNS query logs with filtering and pagination.
func (s *LogsService) Get(ctx context.Context, request *GetLogsRequest) (*LogsResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("get logs: %w", errNilRequest)
	}
	path := logsPath(request.ProfileID)
	query := buildLogsQuery(request.Options)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("get logs: %w", err)
	}

	var response logsResponse
	err = s.client.do(ctx, req, &response)
	if err != nil {
		return nil, fmt.Errorf("get logs: %w", err)
	}

	return &LogsResponse{
		Data:       response.Data,
		Pagination: response.Meta.Pagination,
		Stream:     response.Meta.Stream,
	}, nil
}

// Clear deletes all logs for a profile.
func (s *LogsService) Clear(ctx context.Context, request *ClearLogsRequest) error {
	if request == nil {
		return fmt.Errorf("clear logs: %w", errNilRequest)
	}
	path := logsPath(request.ProfileID)

	req, err := s.client.newRequest(ctx, http.MethodDelete, path, nil, nil)
	if err != nil {
		return fmt.Errorf("clear logs: %w", err)
	}

	err = s.client.do(ctx, req, nil)
	if err != nil {
		return fmt.Errorf("clear logs: %w", err)
	}

	return nil
}

// Download fetches the CSV log archive, following the 302 redirect.
// Caller MUST Close() the returned ReadCloser.
//
// The HTTP client is cloned per-call to zero the overall Timeout — CSV
// archives for high-volume profiles can be tens of MB, easily exceeding
// the SDK default 30s. The Transport (and X-Api-Key injection / proxy
// settings / CheckRedirect) is shared with the SDK default.
func (s *LogsService) Download(ctx context.Context, request *DownloadLogsRequest) (io.ReadCloser, error) {
	if request == nil {
		return nil, fmt.Errorf("download logs: %w", errNilRequest)
	}
	path := logsPath(request.ProfileID) + "/download"

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("download logs: %w", err)
	}

	downloadClient := *s.client.client
	downloadClient.Timeout = 0

	// requestError drops the *url.Error, whose URL may be the redirect
	// target carrying the download token.
	res, err := downloadClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download logs: %w", requestError(req, err))
	}

	if res.StatusCode >= 400 {
		defer res.Body.Close() //nolint:errcheck // a response body's Close error carries nothing the caller can act on
		return nil, fmt.Errorf("download logs: %w", requestError(req, s.client.parseErrorResponse(res)))
	}

	return res.Body, nil
}

// DownloadURL returns the public URL where the CSV log archive can be fetched,
// without following the redirect.
func (s *LogsService) DownloadURL(ctx context.Context, request *DownloadLogsRequest) (*DownloadLogsURLResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("get logs download url: %w", errNilRequest)
	}
	path := logsPath(request.ProfileID) + "/download"
	query := url.Values{}
	query.Set("redirect", "0")

	req, err := s.client.newRequest(ctx, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, fmt.Errorf("get logs download url: %w", err)
	}

	var response struct {
		Data DownloadLogsURLResponse `json:"data"`
	}
	err = s.client.send(ctx, req, &response, false) // the body's URL carries the download token
	if err != nil {
		return nil, fmt.Errorf("get logs download url: %w", err)
	}

	return &response.Data, nil
}

// streamTransport returns rt with ResponseHeaderTimeout disabled, because
// /logs/stream sends its response headers only with the first event. It clones
// rather than mutates, so the caller's transport is untouched, and passes any
// other RoundTripper through as is.
func streamTransport(rt http.RoundTripper) http.RoundTripper {
	switch t := rt.(type) {
	case *http.Transport:
		t = t.Clone()
		t.ResponseHeaderTimeout = 0
		t.DisableKeepAlives = true // one-off transport: close the connection with the stream
		return t
	case *authTransport:
		auth := *t
		auth.rt = streamTransport(t.rt)
		return &auth
	default:
		return rt
	}
}

// Stream consumes the /logs/stream SSE endpoint as an iterator.
// Iteration ends when ctx is cancelled, the connection drops, or the
// server closes the stream. A clean close ends iteration without an error;
// a cancelled ctx yields one error matching ctx.Err(); a dropped connection
// yields the read error. An event that does not decode yields its error and
// the stream continues if the caller does.
//
// The stream is not subject to the transport's ResponseHeaderTimeout
// (the server sends headers only with the first event); use ctx to
// bound the wait.
//
// Caller controls reconnect: track the SSE event id (exposed on
// LogEntry.ID) and pass it via StreamLogsRequest.LastID on the next
// call to resume from the last seen event.
//
// Event size limit: the SSE parser allocates a 1 MiB per-event buffer.
// A single event whose data: payload exceeds this triggers
// bufio.ErrTooLong, which is yielded as the terminal error and ends
// the stream. The limit is not configurable; callers needing a larger
// ceiling must use their own SSE reader.
func (s *LogsService) Stream(ctx context.Context, request *StreamLogsRequest) iter.Seq2[*LogEntry, error] {
	return func(yield func(*LogEntry, error) bool) {
		fail := func(err error) bool { return yield(nil, fmt.Errorf("stream logs: %w", err)) }
		if request == nil {
			fail(errNilRequest)
			return
		}
		path := logsPath(request.ProfileID) + "/stream"
		query := url.Values{}
		if request.Device != "" {
			query.Set("device", request.Device)
		}
		if request.LastID != "" {
			query.Set("id", request.LastID)
		}
		if request.Status != "" {
			query.Set("status", string(request.Status))
		}
		if request.Search != "" {
			query.Set("search", request.Search)
		}
		if request.Raw {
			query.Set("raw", "1")
		}

		req, err := s.client.newRequest(ctx, http.MethodGet, path, query, nil)
		if err != nil {
			fail(err)
			return
		}
		req.Header.Set("Accept", "text/event-stream")

		// SSE connections are long-lived; do NOT use the default Client.Timeout
		// (30s, set in defaultHTTPClient). We need a copy of the *http.Client
		// without the overall timeout, and without the header timeout too.
		streamClient := *s.client.client
		streamClient.Timeout = 0
		streamClient.Transport = streamTransport(streamClient.Transport)

		res, err := streamClient.Do(req)
		if err != nil {
			fail(requestError(req, err))
			return
		}
		defer res.Body.Close() //nolint:errcheck // a response body's Close error carries nothing the caller can act on

		if res.StatusCode != http.StatusOK {
			fail(requestError(req, s.client.parseErrorResponse(res)))
			return
		}

		stopped := false // the consumer has seen its last pair
		err = readSSE(res.Body, func(id, data string) bool {
			if ctx.Err() != nil {
				fail(ctx.Err())
				stopped = true
				return false
			}
			entry := &LogEntry{ID: id}
			if err := json.Unmarshal([]byte(data), entry); err != nil {
				stopped = !fail(fmt.Errorf("decode event: %w", err))
			} else {
				stopped = !yield(entry, nil)
			}
			return !stopped
		})
		switch {
		case stopped:
		case ctx.Err() != nil:
			fail(ctx.Err())
		case err != nil:
			fail(fmt.Errorf("read: %w", err))
		}
	}
}

// readSSE parses the server-sent events in r and calls emit with each
// event's id and data, until r ends or emit returns false. Multi-line data is
// joined with "\n"; an id is kept for later events until the next id line;
// comments and other fields are ignored; an event without data, or one not
// ended by a blank line, is not emitted. A line over 1 MiB fails with
// bufio.ErrTooLong.
func readSSE(r io.Reader, emit func(id, data string) bool) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var id string
	var data strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if v, ok := strings.CutPrefix(line, "data:"); ok {
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimPrefix(v, " ")) // one optional space per the SSE spec
		} else if v, ok := strings.CutPrefix(line, "id:"); ok {
			id = strings.TrimPrefix(v, " ")
		} else if line == "" && data.Len() > 0 {
			if !emit(id, data.String()) {
				return nil
			}
			data.Reset()
		}
	}
	return scanner.Err()
}
