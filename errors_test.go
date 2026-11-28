package nextdns

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestAPIError_Error_CodeOnly(t *testing.T) {
	c := is.New(t)

	err := &APIError{Code: "invalidDomain"}

	c.Equal(err.Error(), "invalidDomain")
}

func TestAPIError_Error_WithDetail(t *testing.T) {
	c := is.New(t)

	err := &APIError{
		Code:   "invalidDomain",
		Detail: "The domain format is invalid",
	}

	c.Equal(err.Error(), "The domain format is invalid [invalidDomain]")
}

func TestAPIError_Error_WithParameter(t *testing.T) {
	c := is.New(t)

	err := &APIError{
		Code:      "required",
		Parameter: "name",
	}

	c.Equal(err.Error(), "required (parameter: name)")
}

func TestAPIError_Error_WithDetailAndParameter(t *testing.T) {
	c := is.New(t)

	err := &APIError{
		Code:      "invalid",
		Detail:    "Invalid value provided",
		Parameter: "domain",
	}

	c.Equal(err.Error(), "Invalid value provided [invalid] (parameter: domain)")
}

func TestAPIError_Is(t *testing.T) {
	c := is.New(t)

	err := &APIError{Code: "duplicate", Detail: "Entry already exists"}
	target := &APIError{Code: "duplicate"}

	c.True(errors.Is(err, target))
}

func TestAPIError_Is_NoMatch(t *testing.T) {
	c := is.New(t)

	err := &APIError{Code: "duplicate"}
	target := &APIError{Code: "invalidDomain"}

	c.True(!errors.Is(err, target))
}

func TestError_Error_NoAPIErrors(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "request failed",
	}

	c.Equal(err.Error(), "request failed (request)")
}

func TestError_Error_SingleAPIError(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "invalidDomain", Detail: "Invalid domain format"},
			},
		},
	}

	c.Equal(err.Error(), "response error received (request): Invalid domain format [invalidDomain]")
}

func TestError_Error_MultipleAPIErrors(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "invalidDomain", Detail: "Invalid domain format"},
				{Code: "duplicate"},
			},
		},
	}

	c.Equal(err.Error(), "response error received (request): Invalid domain format [invalidDomain]; duplicate")
}

func TestError_Error_WithParameter(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{
					Code:   "required",
					Detail: "Field is required",
					Source: ErrorSource{Parameter: "name"},
				},
			},
		},
	}

	c.Equal(err.Error(), "response error received (request): Field is required [required] (parameter: name)")
}

func TestError_Unwrap_NoErrors(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "request failed",
	}

	c.Equal(err.Unwrap(), nil)
}

func TestError_Unwrap_WithErrors(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "invalidDomain", Detail: "Invalid domain"},
				{Code: "duplicate"},
			},
		},
	}

	unwrapped := err.Unwrap()
	c.Equal(len(unwrapped), 2)

	var apiErr *APIError
	c.True(errors.As(unwrapped[0], &apiErr))
	c.Equal(apiErr.Code, "invalidDomain")
	c.Equal(apiErr.Detail, "Invalid domain")
}

func TestError_Unwrap_ErrorsAs(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "duplicate", Detail: "Entry already exists"},
			},
		},
	}

	var apiErr *APIError
	c.True(errors.As(err, &apiErr))
	c.Equal(apiErr.Code, "duplicate")
}

func TestIsNotFound(t *testing.T) {
	c := is.New(t)

	err := &Error{Type: ErrorTypeNotFound, Message: "not found"}
	c.True(IsNotFound(err))

	err2 := &Error{Type: ErrorTypeRequest, Message: "request error"}
	c.True(!IsNotFound(err2))

	c.True(!IsNotFound(errors.New("random error")))
}

func TestIsAuthError(t *testing.T) {
	c := is.New(t)

	err := &Error{Type: ErrorTypeAuthentication, Message: "forbidden"}
	c.True(IsAuthError(err))

	err2 := &Error{Type: ErrorTypeRequest, Message: "request error"}
	c.True(!IsAuthError(err2))
}

func TestIsDuplicateError(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "duplicate"},
			},
		},
	}
	c.True(IsDuplicateError(err))

	err2 := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "invalidDomain"},
			},
		},
	}
	c.True(!IsDuplicateError(err2))
}

func TestHasErrorCode(t *testing.T) {
	c := is.New(t)

	err := &Error{
		Type:    ErrorTypeRequest,
		Message: "response error received",
		Errors: &ErrorResponse{
			Errors: []ErrorDetail{
				{Code: "invalidDomain"},
				{Code: "duplicate"},
			},
		},
	}

	c.True(HasErrorCode(err, "invalidDomain"))
	c.True(HasErrorCode(err, "duplicate"))
	c.True(!HasErrorCode(err, "notFound"))
}

// errorFrom returns the error Profiles.Get yields for a response with the
// given status, content type and body.
func errorFrom(t *testing.T, status int, contentType, body string) error {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Profiles.Get(t.Context(), &GetProfileRequest{ProfileID: "abc123"})
	return err
}

func TestErrorIsSentinels(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		contentType  string
		body         string
		notFound     bool
		unauthorized bool
		duplicate    bool
	}{
		{"404_not_found", http.StatusNotFound, "application/json", `{"errors":[{"code":"notFound"}]}`, true, false, false},
		{"403_text_forbidden", http.StatusForbidden, "text/plain", "Forbidden", false, true, false},
		{"200_duplicate", http.StatusOK, "application/json", `{"errors":[{"code":"duplicate"}]}`, false, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)

			err := errorFrom(t, tt.status, tt.contentType, tt.body)
			c.True(err != nil)
			c.Equal(errors.Is(err, ErrNotFound), tt.notFound)
			c.Equal(errors.Is(err, ErrUnauthorized), tt.unauthorized)
			c.Equal(errors.Is(err, ErrDuplicate), tt.duplicate)
			c.Equal(IsNotFound(err), errors.Is(err, ErrNotFound))
			c.Equal(IsAuthError(err), errors.Is(err, ErrUnauthorized))
			c.Equal(IsDuplicateError(err), errors.Is(err, ErrDuplicate))
		})
	}
}

func TestErrorDetailPointer(t *testing.T) {
	c := is.New(t)

	err := errorFrom(t, http.StatusBadRequest, "application/json",
		`{"errors":[{"code":"extraneous","source":{"pointer":"/fingerprint"}}]}`)

	var e *Error
	c.True(errors.As(err, &e))
	c.Equal(e.Errors.Errors[0].Source.Pointer, "/fingerprint")
	c.True(strings.Contains(err.Error(), "extraneous (pointer: /fingerprint)")) //nolint:tricorder // errstrcmp: the rendered pointer is the contract
}

const (
	extraneousBody = `{"errors":[{"code":"extraneous","source":{"pointer":"/fingerprint"}}]}`
	errorIn200Body = `{"errors":[{"code":"error"}]}`
	nestedErrors   = `{"data":{"errors":[1]}}`
)

func FuzzErrorFromBytes(f *testing.F) {
	// testdata/fuzz/FuzzErrorFromBytes holds the 400 and 403 seeds.
	f.Add(http.StatusOK, []byte(errorIn200Body))
	client := &Client{}
	f.Fuzz(func(t *testing.T, status int, body []byte) {
		e, ok := errors.AsType[*Error](client.errorFromBytes(status, body))
		if !ok || e == nil || e.Error() == "" { //nolint:tricorder // errstrcmp: a non-empty message is the contract
			t.Fatalf("errorFromBytes(%d, %q) = %v, want a non-empty *Error", status, body, e)
		}
	})
}

func FuzzHasTopLevelErrors(f *testing.F) {
	if hasTopLevelErrors([]byte(nestedErrors)) {
		f.Fatalf("hasTopLevelErrors(%s) = true, want false", nestedErrors)
	}
	// testdata/fuzz/FuzzHasTopLevelErrors holds the errorIn200Body seed.
	for _, b := range []string{extraneousBody, "Forbidden", nestedErrors} {
		f.Add([]byte(b))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		if hasTopLevelErrors(body) && !json.Valid(body) {
			t.Fatalf("hasTopLevelErrors(%q) = true for invalid JSON", body)
		}
	})
}
