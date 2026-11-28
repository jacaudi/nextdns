// Package nextdns is a Go client for the NextDNS API.
//
// # Quick start
//
//	import "github.com/jacaudi/nextdns"
//
//	client, err := nextdns.New(nextdns.Secret(os.Getenv("NEXTDNS_API_KEY")))
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	profile, err := client.Profiles.Get(ctx, &nextdns.GetProfileRequest{ProfileID: "abc123"})
//
// # Authentication
//
// Every request needs an API key (https://my.nextdns.io/account), passed as
// New's first argument: New(apiKey, opts...). The key is a Secret, which
// renders as "****" in fmt, slog and JSON output so it does not leak into
// logs.
//
// # HTTP defaults
//
// The default *http.Client has a 30 s overall timeout, a TLS 1.3 floor, a 5 s
// dial timeout, a 5 s TLS handshake timeout and a 10 s response header
// timeout, and honors HTTPS_PROXY, HTTP_PROXY and NO_PROXY through
// http.ProxyFromEnvironment. Pass WithHTTPClient to change any of these.
// Logs.Stream lifts the overall timeout itself (see Streaming).
//
// # Services
//
// The client exposes one Service per logical area of the NextDNS API:
//   - Profiles, Settings (and sub-services: Logs, BlockPage, Performance)
//   - Security (and SecurityTLDs), Privacy (and Blocklists, Natives)
//   - ParentalControl (and Services, Categories)
//   - Allowlist, Denylist, Rewrites
//   - Analytics, Logs, Setup, SetupLinkedIP
//
// # Errors
//
// API errors are wrapped in *Error. Branch on common cases with errors.Is
// and ErrNotFound, ErrUnauthorized or ErrDuplicate, or with HasErrorCode.
// Underlying errors are accessible via errors.As (*APIError).
//
// A request rejected before it is sent (a nil request, or a profile or item
// ID that is empty, "." or "..") returns an error wrapping ErrInvalidRequest;
// check it with errors.Is. Pass IDs raw: the SDK escapes them.
//
// # Streaming
//
// Logs.Stream consumes /logs/stream as a Go 1.23 range-over-func iterator:
//
//	var lastID string
//	for entry, err := range client.Logs.Stream(ctx, req) {
//	    if err != nil { /* resume with lastID */ break }
//	    lastID = entry.ID
//	    process(entry)
//	}
//
// Each LogEntry carries the SSE event id in entry.ID. Pass that id as
// StreamLogsRequest.LastID on a subsequent call to resume after a drop.
// When the server closes the stream cleanly, iteration ends without an error.
//
// The streaming HTTP client clones the configured client and zeroes its
// Timeout. When the transport is an *http.Transport (the SDK default, or
// one passed via WithHTTPClient), each stream also gets its own clone of
// it with ResponseHeaderTimeout disabled, because /logs/stream sends its
// response headers only with the first event. The caller's transport is
// never modified; any other http.RoundTripper is used as is. Use ctx to
// bound how long a stream may wait. Exception: a transport set up with
// golang.org/x/net/http2.ConfigureTransport routes HTTP/2 through its
// original http2.Transport, which may still apply the original's
// ResponseHeaderTimeout.
//
// See examples/ for runnable demos.
package nextdns
