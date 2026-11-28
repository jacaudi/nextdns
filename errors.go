package nextdns

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrorType defines the code of an error.
type ErrorType string

// ErrEmptyAPIToken is returned when an empty API token is provided during client initialization.
var ErrEmptyAPIToken = errors.New("api key must not be empty")

// ErrInvalidRequest is returned, wrapped with the reason, when a request is
// rejected before it is sent: a nil request, or a profile or item ID that is
// empty, "." or "..".
var ErrInvalidRequest = errors.New("invalid request")

// Sentinels an *Error matches with errors.Is: ErrNotFound for a 404,
// ErrUnauthorized for a 403, and ErrDuplicate when any error detail has
// the code "duplicate".
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrDuplicate    = errors.New("duplicate")
)

var errNilRequest = fmt.Errorf("%w: request must not be nil", ErrInvalidRequest)

const (
	errInternalServiceError = "internal service error received"
	errResponseError        = "response error received"
	errMalformedError       = "malformed response body received"
	errMalformedErrorBody   = "malformed error response body received"
)

// ErrorType constants classify errors returned by the NextDNS Client.
const (
	ErrorTypeServiceError   ErrorType = "service_error"  // Internal service error.
	ErrorTypeRequest        ErrorType = "request"        // Regular request error.
	ErrorTypeMalformed      ErrorType = "malformed"      // Response body is malformed.
	ErrorTypeAuthentication ErrorType = "authentication" // Authentication error.
	ErrorTypeNotFound       ErrorType = "not_found"      // Resource not found.
)

// ErrorResponse represents the error response from the NextDNS API.
type ErrorResponse struct {
	Errors []ErrorDetail `json:"errors"`
}

// ErrorDetail is one entry of an ErrorResponse.
type ErrorDetail struct {
	Code   string      `json:"code"`
	Detail string      `json:"detail,omitempty"`
	Source ErrorSource `json:"source,omitzero"`
}

// ErrorSource names the request part an ErrorDetail is about: a query
// parameter, or a JSON pointer into the request body.
type ErrorSource struct {
	Parameter string `json:"parameter,omitempty"`
	Pointer   string `json:"pointer,omitempty"`
}

func (d ErrorDetail) apiError() *APIError {
	return &APIError{Code: d.Code, Detail: d.Detail, Parameter: d.Source.Parameter, Pointer: d.Source.Pointer}
}

// Error represents the error from the Client.
type Error struct {
	Type    ErrorType
	Message string
	Errors  *ErrorResponse
	Meta    map[string]string
}

// APIError represents a single error from the NextDNS API.
type APIError struct {
	Code      string
	Detail    string
	Parameter string
	Pointer   string
}

// Error returns the string representation of the API error.
func (e *APIError) Error() string {
	s := e.Code
	if e.Detail != "" {
		s = fmt.Sprintf("%s [%s]", e.Detail, e.Code)
	}
	if e.Parameter != "" {
		s += fmt.Sprintf(" (parameter: %s)", e.Parameter)
	}
	if e.Pointer != "" {
		s += fmt.Sprintf(" (pointer: %s)", e.Pointer)
	}
	return s
}

// Is reports whether the error matches the target by comparing error codes.
func (e *APIError) Is(target error) bool {
	t, ok := target.(*APIError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Error returns the string representation of the error.
func (e *Error) Error() string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s (%s)", e.Message, e.Type)

	if e.Errors != nil && len(e.Errors.Errors) > 0 {
		out.WriteString(": ")
		for i, er := range e.Errors.Errors {
			if i > 0 {
				out.WriteString("; ")
			}
			out.WriteString(er.apiError().Error())
		}
	}

	return out.String()
}

// Unwrap returns the underlying API errors for use with errors.Is and errors.As.
// Returns nil if there are no underlying API errors.
func (e *Error) Unwrap() []error {
	if e.Errors == nil || len(e.Errors.Errors) == 0 {
		return nil
	}

	errs := make([]error, len(e.Errors.Errors))
	for i, d := range e.Errors.Errors {
		errs[i] = d.apiError()
	}
	return errs
}

// Is reports whether e matches ErrNotFound, ErrUnauthorized or ErrDuplicate.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.Type == ErrorTypeNotFound
	case ErrUnauthorized:
		return e.Type == ErrorTypeAuthentication
	case ErrDuplicate:
		return e.Errors != nil && slices.ContainsFunc(e.Errors.Errors, func(d ErrorDetail) bool { return d.Code == "duplicate" })
	}
	return false
}

// IsNotFound reports whether errors.Is(err, ErrNotFound).
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsAuthError reports whether errors.Is(err, ErrUnauthorized).
func IsAuthError(err error) bool { return errors.Is(err, ErrUnauthorized) }

// IsDuplicateError reports whether errors.Is(err, ErrDuplicate).
func IsDuplicateError(err error) bool { return errors.Is(err, ErrDuplicate) }

// HasErrorCode returns true if the error contains the specified error code.
func HasErrorCode(err error, code string) bool {
	var e *Error
	if errors.As(err, &e) && e.Errors != nil {
		for _, apiErr := range e.Errors.Errors {
			if apiErr.Code == code {
				return true
			}
		}
	}
	return false
}
