// Package nextdns is a Go client for the NextDNS API.
//
// # Quick start
//
//	import "github.com/jacaudi/nextdns-go/nextdns"
//
//	client, err := nextdns.New(
//	    nextdns.WithAPIKey(nextdns.Secret(os.Getenv("NEXTDNS_API_KEY"))),
//	)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	profile, err := client.Profiles.Get(ctx, &nextdns.GetProfileRequest{ProfileID: "abc123"})
//
// # Authentication
//
// All requests require an API key (https://my.nextdns.io/account) supplied via
// the WithAPIKey client option. The Secret wrapper hides the value in fmt and
// JSON output to reduce accidental leakage. See go-standards.md §15.2.
//
// # HTTP defaults
//
// The default *http.Client has a 30 second overall timeout, a TLS 1.3 floor,
// a tuned transport (30s dial, 5s TLS handshake, 10s response header), and
// respects HTTPS_PROXY/HTTP_PROXY/NO_PROXY env vars via
// http.ProxyFromEnvironment. Override with WithHTTPClient when you need
// different behavior — for example, to disable the overall timeout for
// long-lived streaming endpoints.
//
// # Services
//
// The client exposes one Service per logical area of the NextDNS API:
//   - Profiles, Settings (and sub-services: Logs, BlockPage, Performance)
//   - Security (and SecurityTlds), Privacy (and Blocklists, Natives)
//   - ParentalControl (and Services, Categories)
//   - Allowlist, Denylist, Rewrites
//   - Analytics, Logs, Setup, SetupLinkedIP
//
// # Errors
//
// API errors are wrapped in *Error. Use the helpers IsNotFound, IsAuthError,
// IsDuplicateError, or HasErrorCode to branch on common cases. Underlying
// errors are accessible via errors.As (*APIError).
//
// A request rejected before it is sent (a nil request, or a profile or item
// ID that is empty, "." or "..") returns an error wrapping ErrInvalidRequest;
// check it with errors.Is. Pass IDs raw: the SDK escapes them.
//
// # Rate limiting
//
// NextDNS sends no X-RateLimit-* headers today, so the deprecated
// WithRateLimitObserver always reports a zero RateLimit.
//
// # Streaming
//
// Logs.Stream consumes /logs/stream as a Go 1.23 range-over-func iterator:
//
//	var lastID string
//	for entry, err := range client.Logs.Stream(ctx, req) {
//	    if errors.Is(err, io.EOF) { break }
//	    if err != nil { /* resume with lastID */ break }
//	    lastID = entry.ID
//	    process(entry)
//	}
//
// Each LogEntry carries the SSE event id in entry.ID. Pass that id as
// StreamLogsRequest.LastID on a subsequent call to resume after a drop.
// On clean server-initiated EOF, the iterator yields (nil, io.EOF).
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
