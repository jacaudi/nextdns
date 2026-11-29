package nextdns

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

const (
	baseURL     = "https://api.nextdns.io/"
	contentType = "application/json"
	modulePath  = "github.com/jacaudi/nextdns"
)

// userAgentFor returns the User-Agent for the SDK version recorded in bi:
// the main module's version when the SDK is the main module, else its
// dependency version, else "dev".
func userAgentFor(bi *debug.BuildInfo, ok bool) string {
	version := "dev"
	if ok {
		var v string
		if bi.Main.Path == modulePath {
			v = bi.Main.Version
		} else if i := slices.IndexFunc(bi.Deps, func(m *debug.Module) bool { return m.Path == modulePath }); i >= 0 {
			v = bi.Deps[i].Version
		}
		if v != "" && v != "(devel)" {
			version = v
		}
	}
	return "jacaudi-nextdns/" + version + " (+https://" + modulePath + ")"
}

// defaultHTTPClient returns the SDK's default *http.Client.
// It carries an overall request timeout, a TLS 1.3 floor, and dial, TLS
// handshake and response header timeouts.
func defaultHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: stripAuthOnCrossHost,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment, // honors HTTPS_PROXY/HTTP_PROXY/NO_PROXY
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS13,
			},
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			MaxConnsPerHost:       25,
			ForceAttemptHTTP2:     true,
		},
	}
}

// stripAuthOnCrossHost is the SDK's default CheckRedirect: it preserves the
// stdlib's default 10-redirect cap and removes X-Api-Key + Authorization from
// requests whose target host differs from the previous request's host.
//
// Defense in depth: today the logs/download redirect stays on api.nextdns.io,
// but if a redirect ever leaves the API host the key must not follow it.
// Go's stdlib only strips Authorization/Cookie/WWW-Authenticate on cross-host
// redirects, NOT custom X-* headers — without this, X-Api-Key would propagate.
func stripAuthOnCrossHost(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if len(via) == 0 {
		return nil
	}
	prev := via[len(via)-1].URL.Host
	if !strings.EqualFold(req.URL.Host, prev) {
		req.Header.Del("X-Api-Key")
		req.Header.Del("Authorization")
	}
	return nil
}

// Client represents a NextDNS client.
type Client struct {
	client    *http.Client
	baseURL   *url.URL
	userAgent string

	// Service for the Profile.
	Profiles *ProfilesService

	// Services for the Allowlist and Denylist.
	Allowlist *AllowlistService
	Denylist  *DenylistService

	// Services for the ParentalControl.
	ParentalControl           *ParentalControlService
	ParentalControlServices   *ParentalControlServicesService
	ParentalControlCategories *ParentalControlCategoriesService

	// Services for the Privacy.
	Privacy           *PrivacyService
	PrivacyBlocklists *PrivacyBlocklistsService
	PrivacyNatives    *PrivacyNativesService

	// Services for the Settings.
	Settings            *SettingsService
	SettingsLogs        *SettingsLogsService
	SettingsBlockPage   *SettingsBlockPageService
	SettingsPerformance *SettingsPerformanceService

	// Services for the Security.
	Security *SecurityService
	// Deprecated: NextDNS deprecated manual TLD blocking; block a TLD with a Denylist entry (for example ID "zip"). The endpoints stay available with no scheduled removal date.
	SecurityTLDs *SecurityTLDsService

	// Services for the Rewrites.
	Rewrites *RewritesService

	// Services for the Setup.
	Setup         *SetupService
	SetupLinkedIP *SetupLinkedIPService

	// Services for Analytics.
	Analytics *AnalyticsService

	// Services for Logs.
	Logs *LogsService

	// Optional debug logger; when set, the SDK logs requests and responses
	// at slog.LevelDebug.
	debugLogger *slog.Logger
}

// ClientOption is a function that can be used to customize the client.
type ClientOption func(c *Client) error

// WithBaseURL sets the base URL of the NextDNS API.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) error {
		parsedURL, err := url.Parse(baseURL)
		if err != nil {
			return err
		}

		c.baseURL = parsedURL
		return nil
	}
}

// WithLogger sets a slog.Logger used by the SDK to emit request/response
// debug records at slog.LevelDebug. When unset, the SDK emits nothing.
//
// The SDK logs at Debug only, never at Info or above; the caller's handler
// level decides whether the records are kept. Response bodies are logged,
// except those carrying a secret (the logs download URL, the linked-IP
// update token), which are logged as "****".
func WithLogger(logger *slog.Logger) ClientOption {
	return func(c *Client) error {
		c.debugLogger = logger
		return nil
	}
}

// WithHTTPClient sets a custom HTTP client that can be used for requests.
// New works on a shallow copy, so the client is never modified and changes
// made to its fields after New are not seen; its Transport, Jar and
// CheckRedirect are shared by reference. A nil client means the SDK default.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) error {
		if client == nil {
			client = defaultHTTPClient()
		}

		c.client = client
		return nil
	}
}

// New returns a NextDNS client that authenticates with apiKey. It returns
// ErrEmptyAPIToken when apiKey is empty.
//
// The X-Api-Key header is sent only to the base URL's scheme and host, so
// the key cannot leak if a redirect leaves the API host or its scheme. New wraps the transport
// on a copy of the *http.Client, so a client passed to WithHTTPClient
// (http.DefaultClient included) is never modified.
func New(apiKey Secret, opts ...ClientOption) (*Client, error) {
	if apiKey.Expose() == "" {
		return nil, ErrEmptyAPIToken
	}

	baseURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	c := &Client{
		client:    defaultHTTPClient(),
		baseURL:   baseURL,
		userAgent: userAgentFor(debug.ReadBuildInfo()),
	}

	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	hc := *c.client // shallow copy: never write to a client the caller owns
	hc.Transport = &authTransport{
		// A nil Transport gets the SDK's, never http.DefaultTransport.
		rt:            cmp.Or(hc.Transport, defaultHTTPClient().Transport),
		apiKey:        apiKey,
		trustedScheme: c.baseURL.Scheme,
		trustedHost:   c.baseURL.Host,
	}
	c.client = &hc

	// Initialize the services for the Profile.
	c.Profiles = &ProfilesService{client: c}

	// Initialize the services for the Allowlist and Denylist.
	c.Allowlist = &AllowlistService{client: c}
	c.Denylist = &DenylistService{client: c}

	// Initialize the services for the ParentalControl.
	c.ParentalControl = &ParentalControlService{client: c}
	c.ParentalControlServices = &ParentalControlServicesService{client: c}
	c.ParentalControlCategories = &ParentalControlCategoriesService{client: c}

	// Initialize the services for the Privacy.
	c.Privacy = &PrivacyService{client: c}
	c.PrivacyBlocklists = &PrivacyBlocklistsService{client: c}
	c.PrivacyNatives = &PrivacyNativesService{client: c}

	// Initialize the services for the Settings.
	c.Settings = &SettingsService{client: c}
	c.SettingsLogs = &SettingsLogsService{client: c}
	c.SettingsBlockPage = &SettingsBlockPageService{client: c}
	c.SettingsPerformance = &SettingsPerformanceService{client: c}

	// Initialize the services for the Security.
	c.Security = &SecurityService{client: c}
	c.SecurityTLDs = &SecurityTLDsService{client: c}

	// Initialize the services for the Rewrites.
	c.Rewrites = &RewritesService{client: c}

	// Initialize the services for the Setup.
	c.Setup = &SetupService{client: c}
	c.SetupLinkedIP = &SetupLinkedIPService{client: c}

	// Initialize the services for Analytics.
	c.Analytics = &AnalyticsService{client: c}

	// Initialize the services for Logs.
	c.Logs = &LogsService{client: c}

	return c, nil
}

// apiRequest is one API call: its method, path, optional query and body,
// and whether the response body must be redacted from the debug log and
// from errors (it carries a secret, such as the linked-IP update token).
type apiRequest struct {
	method, path   string
	query          url.Values
	body           any
	redactResponse bool
}

// call sends r and decodes the response into out, wrapping any error with op.
func (c *Client) call(ctx context.Context, op string, r apiRequest, out any) error {
	req, err := c.newRequest(ctx, r.method, r.path, r.query, r.body)
	if err == nil {
		err = c.send(req, out, !r.redactResponse)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// send executes req and decodes the response into v; logBody controls
// whether the debug log and a decode error's Meta record the response body.
func (c *Client) send(req *http.Request, v any, logBody bool) error {
	res, err := c.client.Do(req)
	if err != nil {
		return requestError(req, err)
	}
	defer res.Body.Close() //nolint:errcheck // a response body's Close error carries nothing the caller can act on

	if err := c.handleResponse(res, v, logBody); err != nil {
		return requestError(req, err)
	}
	return nil
}

// requestError prefixes err with req's method and path. A *url.Error is
// replaced by its Err, because its text carries the full request URL.
func requestError(req *http.Request, err error) error {
	if ue, ok := errors.AsType[*url.Error](err); ok {
		err = ue.Err
	}
	return fmt.Errorf("%s %s: %w", req.Method, req.URL.EscapedPath(), err)
}

// handleResponse handles the response from the NextDNS API and decodes the response into v if provided.
// The goal is to handle the common errors that can occur when making a request to the NextDNS API,
// and also provide custom error responses for the client.
func (c *Client) handleResponse(res *http.Response, v any, logBody bool) error {
	out, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if c.debugLogger != nil {
		body := redacted
		if logBody {
			body = string(out)
		}
		c.debugLogger.Debug("nextdns response",
			"status", res.StatusCode,
			"body", body)
	}

	// If there is no response body, then we don't need to do anything.
	if res.StatusCode == http.StatusNoContent {
		return nil
	}

	// If the response is not a 200, then we need to handle the error.
	// TODO(jacaudi): Report the behavior to NextDNS, but there are errors that return HTTP 200 ("duplicate" case). See https://github.com/jacaudi/nextdns-go/issues/8
	if res.StatusCode >= http.StatusBadRequest || hasTopLevelErrors(out) {
		return c.errorFromBytes(res.StatusCode, out)
	}

	// Returns if there is no object to decode.
	if v == nil {
		return nil
	}

	// Sets some default additional informations that can be used by the client to debug the error.
	meta := map[string]string{
		"body":        redacted,
		"http_status": http.StatusText(res.StatusCode),
	}
	if logBody {
		meta["body"] = string(out)
	}

	// Decodes the response body into the provided object.
	err = json.Unmarshal(out, &v)
	if err != nil {
		if jsonErr, ok := errors.AsType[*json.SyntaxError](err); ok {
			meta["err"] = jsonErr.Error()
			return &Error{
				Type:    ErrorTypeMalformed,
				Message: errMalformedError,
				Errors:  nil,
				Meta:    meta,
			}
		}
		return err
	}

	return nil
}

// hasTopLevelErrors reports whether a body carries a non-empty top-level
// "errors" array; a key or value named "errors" deeper in the body does not count.
func hasTopLevelErrors(body []byte) bool {
	var probe struct {
		Errors []json.RawMessage `json:"errors"`
	}
	return json.Unmarshal(body, &probe) == nil && len(probe.Errors) > 0
}

// parseErrorResponse reads an *http.Response whose body is expected to be a
// NextDNS error payload, attempts to decode the JSON into *Error, and returns
// the typed error (falling back to a generic status-code error if the body is
// unreadable or malformed). The caller is responsible for closing res.Body.
//
// This is the entry point for callers that bypass handleResponse — currently
// Logs.Download and Logs.Stream, whose success-path bodies are not JSON and
// therefore can't be funneled through handleResponse. handleResponse itself
// goes through errorFromBytes directly because it has already read the body.
//
// Note: does NOT assume res.StatusCode >= 400. handleResponse also routes 200
// responses whose body has a top-level "errors" array through here (see the NextDNS
// "duplicate" quirk), and callers that detect a failure by content-type or
// other heuristic may legitimately invoke this on a 2xx status.
func (c *Client) parseErrorResponse(res *http.Response) error {
	out, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	return c.errorFromBytes(res.StatusCode, out)
}

// errorFromBytes maps a (status code, raw body) pair to the SDK's typed
// *Error. Shared between handleResponse (which has already read the body)
// and parseErrorResponse (which reads it for non-JSON-body callers).
//
// Behavior:
//   - 5xx: short-circuit to ErrorTypeServiceError without decoding the body.
//   - Status → ErrorType mapping: 403 → Authentication, 404 → NotFound,
//     everything else → Request. The status decides, so a non-JSON body
//     (the API sends text/plain "Forbidden") keeps its meaning.
//   - Otherwise: decode body as *ErrorResponse. A body that does not decode
//     (not JSON, or JSON of another shape) keeps the status type for 403/404
//     and returns ErrorTypeMalformed otherwise.
//
// The meta map carries the raw body and status text (and, on syntax error,
// the json.SyntaxError text) to aid debugging.
func (c *Client) errorFromBytes(statusCode int, body []byte) error {
	meta := map[string]string{
		"body":        string(body),
		"http_status": http.StatusText(statusCode),
	}

	if statusCode >= http.StatusInternalServerError {
		return &Error{
			Type:    ErrorTypeServiceError,
			Message: errInternalServiceError,
			Errors:  nil,
			Meta:    meta,
		}
	}

	// Sets custom error messages for the client based on the HTTP status code.
	var errType ErrorType

	switch statusCode {
	case http.StatusForbidden:
		errType = ErrorTypeAuthentication
	case http.StatusNotFound:
		errType = ErrorTypeNotFound
	default:
		errType = ErrorTypeRequest
	}

	// Tries to handle the error response body from the NextDNS API,
	// encapsulated in a client error.
	errorRes := &ErrorResponse{}
	if err := json.Unmarshal(body, errorRes); err != nil {
		meta["err"] = err.Error()
		if errType == ErrorTypeRequest {
			errType = ErrorTypeMalformed
		}
		return &Error{
			Type:    errType,
			Message: errMalformedErrorBody,
			Errors:  nil,
			Meta:    meta,
		}
	}

	// Returns the error response from the NextDNS API encapsulated in a client error.
	return &Error{
		Type:    errType,
		Message: errResponseError,
		Errors:  errorRes,
		Meta:    meta,
	}
}

// escapeSegment returns id as one URL path segment. It percent-encodes every
// byte that is not an RFC 3986 pchar, so the result is always valid encoding
// and url.Parse keeps it verbatim; pchars such as "*", ";" and ":" go on the
// wire raw. Callers pass raw IDs: "%2F" is sent as literal text.
func escapeSegment(id string) string {
	const keep = "-._~!$&'()*+,;=:@"
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := range len(id) {
		ch := id[i]
		if 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || '0' <= ch && ch <= '9' || strings.IndexByte(keep, ch) >= 0 {
			b.WriteByte(ch)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[ch>>4])
		b.WriteByte(hex[ch&15])
	}
	return b.String()
}

// writeForms returns a new slice holding forWrite of each element of s.
func writeForms[T any](s []T, forWrite func(T) T) []T {
	out := slices.Clone(s)
	for i, e := range out {
		out[i] = forWrite(e)
	}
	return out
}

// newRequest creates a new HTTP request with optional query parameters and body.
// Pass nil for query and/or body when not needed.
func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	// The path helpers escape every ID, so an empty or dot segment can only
	// come from an empty, "." or ".." ID, which would retarget the request.
	// The text before ";" counts: servlet-style servers read "..;x" as ".."
	// and ";x" as "".
	if slices.ContainsFunc(strings.Split(path, "/"), func(seg string) bool {
		name, _, _ := strings.Cut(seg, ";")
		return name == "" || name == "." || name == ".."
	}) {
		return nil, fmt.Errorf(`%s /%s: %w: a profile or item ID must not be empty, "." or ".."`, method, path, ErrInvalidRequest)
	}

	u, err := c.baseURL.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("%s /%s: %w", method, path, err)
	}

	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	var (
		bodyReader io.Reader
		bodyBuf    *bytes.Buffer // captured for debug; nil if no body
	)
	if body != nil && method != http.MethodGet {
		bodyBuf = new(bytes.Buffer)
		if err := json.NewEncoder(bodyBuf).Encode(body); err != nil {
			return nil, fmt.Errorf("%s /%s: %w", method, path, err)
		}
		bodyReader = bodyBuf
	}

	if c.debugLogger != nil {
		if bodyBuf == nil {
			c.debugLogger.DebugContext(ctx, "nextdns request",
				"method", method,
				"url", u.String())
		} else {
			c.debugLogger.DebugContext(ctx, "nextdns request",
				"method", method,
				"url", u.String(),
				"body", strings.TrimSuffix(bodyBuf.String(), "\n"))
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("%s /%s: %w", method, path, err)
	}

	if method != http.MethodGet {
		// Every non-GET advertises JSON content even when the body is empty:
		// some strict gateways validate Content-Type even on DELETE.
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", contentType)
	req.Header.Set("User-Agent", c.userAgent)
	return req, nil
}

// authTransport adds the NextDNS authentication header to outgoing requests
// whose scheme and host match the configured trusted scheme and host.
type authTransport struct {
	rt     http.RoundTripper
	apiKey Secret
	// trustedScheme and trustedHost are the only scheme and host that
	// receive X-Api-Key.
	trustedScheme, trustedHost string
}

// authTransportRedacted is how fmt and slog render an authTransport.
const authTransportRedacted = "authTransport{apiKey:" + redacted + "}"

// Format implements fmt.Formatter so no verb prints the key, from a pointer or
// a copy: fmt reaches unexported fields by reflection and never calls
// Secret.Format on them.
func (authTransport) Format(f fmt.State, _ rune) {
	if _, err := io.WriteString(f, authTransportRedacted); err != nil {
		return
	}
}

// LogValue implements slog.LogValuer.
func (authTransport) LogValue() slog.Value { return slog.StringValue(authTransportRedacted) }

// RoundTrip adds the authorization header to a CLONE of the inbound request,
// per the http.RoundTripper contract ("RoundTrip should not modify the
// request"). Uses Set rather than Add so retries through the same transport
// do not accumulate duplicate X-Api-Key headers.
//
// The header is only attached when the request's scheme and host match the
// base URL's (case-insensitive per RFC 3986 and RFC 4343), so the key never
// goes over a scheme the base URL did not choose, such as plain http. On a
// cross-host redirect the key is withheld so it cannot leak to third-party
// access logs or proxies (the logs/download redirect stays on the API host
// today). An empty
// trusted host is treated as no-trust (the key is withheld) so the check
// fails secure even though net/http rejects empty-Host requests in practice.
func (t authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	if t.trustedHost != "" && strings.EqualFold(clone.URL.Scheme, t.trustedScheme) && strings.EqualFold(clone.URL.Host, t.trustedHost) {
		clone.Header.Set("X-Api-Key", t.apiKey.Expose())
	}
	return t.rt.RoundTrip(clone)
}
