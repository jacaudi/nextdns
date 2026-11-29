package nextdns

import (
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/matryer/is"
)

// pathServer records the escaped path of the last request it received.
func pathServer(t *testing.T) (*Client, *atomic.Value, *atomic.Int64) {
	t.Helper()
	var path atomic.Value
	var hits atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		path.Store(r.URL.EscapedPath())
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	return client, &path, &hits
}

// sent is the last request a recordServer received.
type sent struct {
	method, path string
	body         []byte
}

// recordServer answers GET with getBody and every other method with 204, and
// records the last non-GET request.
func recordServer(t *testing.T, getBody string) (*Client, *sent) {
	t.Helper()
	var last sent
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(getBody))
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		last = sent{r.Method, r.URL.EscapedPath(), body}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	return client, &last
}

// decodeJSON decodes s so two bodies compare by value, not by key order.
func decodeJSON[T ~string | ~[]byte](t *testing.T, s T) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("decode %q: %v", s, err)
	}
	return v
}

type serviceMethod struct {
	name string // "Service.Method"
	fn   reflect.Value
}

// serviceMethods lists every method of every service on client, so a new
// method is covered without editing these tests.
func serviceMethods(client *Client) []serviceMethod {
	var out []serviceMethod
	v := reflect.ValueOf(client).Elem()
	for i := range v.NumField() {
		svc := v.Field(i)
		if !v.Type().Field(i).IsExported() || svc.Kind() != reflect.Pointer {
			continue
		}
		for j := range svc.NumMethod() {
			out = append(out, serviceMethod{v.Type().Field(i).Name + "." + svc.Type().Method(j).Name, svc.Method(j)})
		}
	}
	return out
}

// callErr calls a service method with req and returns its error, reading the
// first value of a Stream iterator and closing a Download body.
func callErr(t *testing.T, m, req reflect.Value) (err error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked: %v", r)
		}
	}()
	out := m.Call([]reflect.Value{reflect.ValueOf(t.Context()), req})
	last := out[len(out)-1].Interface()
	if seq, ok := last.(iter.Seq2[*LogEntry, error]); ok {
		for _, err := range seq {
			return err
		}
		return nil
	}
	if rc, ok := reflect.TypeAssert[io.ReadCloser](out[0]); ok && rc != nil {
		_ = rc.Close()
	}
	err, _ = last.(error)
	return err
}

func TestPathIDsAreEscaped(t *testing.T) {
	client, path, _ := pathServer(t)
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"dot_dot", "../../x", "/profiles/..%2F..%2Fx/logs"},
		{"query_and_fragment", "abc?limit=1#", "/profiles/abc%3Flimit=1%23/logs"},
		{"nested_path", "abc/denylist/evil.com", "/profiles/abc%2Fdenylist%2Fevil.com/logs"},
		{"sub_delims", "*.example.com;a,b", "/profiles/*.example.com;a,b/logs"}, // sub-delims go out raw
		{"pre_escaped", "a%2Fb", "/profiles/a%252Fb/logs"},                      // IDs are raw, never pre-escaped
		{"space", "x y/../../z", "/profiles/x%20y%2F..%2F..%2Fz/logs"},          // a byte url.Parse would re-escape
		{"non_ASCII", "ü/../x", "/profiles/%C3%BC%2F..%2Fx/logs"},
		{"backslash", `\/../x`, "/profiles/%5C%2F..%2Fx/logs"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			_, _ = client.Logs.Get(t.Context(), &GetLogsRequest{ProfileID: tt.id}) // only the path matters
			c.Equal(path.Load(), tt.want)
		})
	}
}

func TestEveryMethodEscapesPathIDs(t *testing.T) {
	const evil = "ü/../../x" // non-ASCII: url.Parse must keep the escaped "/"
	client, path, _ := pathServer(t)
	for _, sm := range serviceMethods(client) {
		t.Run(sm.name, func(t *testing.T) {
			m := sm.fn
			req := reflect.New(m.Type().In(1).Elem())
			set := false // convention: every path field is a string named *ID
			for _, f := range reflect.VisibleFields(req.Elem().Type()) {
				if f.Type.Kind() == reflect.String && strings.HasSuffix(f.Name, "ID") {
					req.Elem().FieldByIndex(f.Index).SetString(evil)
					set = true
				}
			}
			if !set {
				t.Skip("no ID in the path")
			}
			path.Store("")

			_ = callErr(t, m, req) // the {} reply may not decode; only the path matters

			c := is.New(t)
			got, ok := path.Load().(string)
			c.True(ok)
			id, _, _ := strings.Cut(strings.TrimPrefix(got, "/profiles/"), "/")
			c.Equal(id, "%C3%BC%2F..%2F..%2Fx") // the profile ID stays in one escaped segment
			var escaped []string
			for seg := range strings.SplitSeq(got, "/") {
				if seg == "." || seg == ".." || seg == "x" {
					escaped = append(escaped, seg)
				}
			}
			c.Equal(escaped, []string(nil)) // no ID escaped its segment
		})
	}
}

func TestInvalidPathIDsAreRejected(t *testing.T) {
	client, _, hits := pathServer(t)
	tests := []struct {
		name      string
		profileID string
		id        string
	}{
		{"empty_profile_ID", "", "x"},
		{"dot_profile_ID", ".", "x"},
		{"dot_dot_profile_ID", "..", "x"},
		{"dot_dot_matrix_param_ID", "..;x", "x"}, // servlet-style servers read "..;" as ".."
		{"dot_dot_item_ID", "abc", ".."},
		{"empty_item_ID", "abc", ""},
		{"matrix_param_only_profile_ID", ";x", "x"}, // servlet-style servers read ";x" as ""
		{"matrix_param_only_item_ID", "abc", ";x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			before := hits.Load()
			err := client.Denylist.Delete(t.Context(), &DeleteDenylistRequest{ProfileID: tt.profileID, ID: tt.id})
			c.True(errors.Is(err, ErrInvalidRequest))
			c.Equal(hits.Load(), before) // nothing was sent
		})
	}
}

func TestEveryMethodRejectsNilRequest(t *testing.T) {
	client, _, hits := pathServer(t)
	for _, sm := range serviceMethods(client) {
		t.Run(sm.name, func(t *testing.T) {
			m := sm.fn
			if sm.name == "Profiles.List" {
				t.Skip("a nil request is valid: List has only optional fields")
			}
			c := is.New(t)
			before := hits.Load()

			err := callErr(t, m, reflect.Zero(m.Type().In(1)))

			c.True(errors.Is(err, ErrInvalidRequest))
			c.Equal(hits.Load(), before) // nothing was sent
		})
	}
}

func TestRequestErrorNamesMethodAndPath(t *testing.T) {
	const prefix = "GET /profiles/abc123/denylist: "

	t.Run("not_found", func(t *testing.T) {
		c := is.New(t)

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"notFound"}]}`))
		}))
		defer ts.Close()
		client, err := New("k", WithBaseURL(ts.URL))
		c.NoErr(err)

		_, err = client.Denylist.List(t.Context(), &ListDenylistRequest{ProfileID: "abc123"})
		c.True(strings.Contains(err.Error(), prefix)) //nolint:tricorder // errstrcmp: the method and path in the text are the contract
		c.True(errors.Is(err, ErrNotFound))
	})

	t.Run("closed_server", func(t *testing.T) {
		c := is.New(t)

		ts := httptest.NewServer(http.NotFoundHandler())
		client, err := New("k", WithBaseURL(ts.URL))
		c.NoErr(err)
		ts.Close()

		_, err = client.Denylist.List(t.Context(), &ListDenylistRequest{ProfileID: "abc123"})
		c.True(strings.Contains(err.Error(), prefix))     //nolint:tricorder // errstrcmp: the method and path in the text are the contract
		c.True(!strings.Contains(err.Error(), "http://")) //nolint:tricorder // errstrcmp: the URL's absence from the text is the contract
	})

	t.Run("escaped_id", func(t *testing.T) {
		c := is.New(t)

		ts := httptest.NewServer(http.NotFoundHandler())
		defer ts.Close()
		client, err := New("k", WithBaseURL(ts.URL))
		c.NoErr(err)

		_, err = client.Denylist.List(t.Context(), &ListDenylistRequest{ProfileID: "a/b"})
		_, path, _ := strings.Cut(err.Error(), "GET ")
		path, _, _ = strings.Cut(path, ":")
		c.Equal(path, "/profiles/a%2Fb/denylist")
	})
}

// notFoundClient returns a client whose server answers every request 404.
func notFoundClient(t *testing.T) *Client {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"code":"notFound"}]}`))
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestEveryServiceErrorNamesOperationOnce(t *testing.T) {
	client := notFoundClient(t)
	for _, sm := range serviceMethods(client) {
		t.Run(sm.name, func(t *testing.T) {
			c := is.New(t)
			req := reflect.New(sm.fn.Type().In(1).Elem())
			for _, f := range reflect.VisibleFields(req.Elem().Type()) {
				switch {
				case f.Type.Kind() != reflect.String:
				case f.Name == "ProfileID":
					req.Elem().FieldByIndex(f.Index).SetString("abc123")
				case strings.HasSuffix(f.Name, "ID"):
					req.Elem().FieldByIndex(f.Index).SetString("x")
				}
			}

			err := callErr(t, sm.fn, req)

			c.True(err != nil)
			msg := err.Error() //nolint:tricorder // errstrcmp: the operation, method and path in the text are the contract
			c.Equal(strings.Count(msg, " /profiles"), 1)
			c.True(strings.Index(msg, ": ") < strings.Index(msg, " /profiles"))
			c.True(!strings.Contains(msg, "error making"))
			c.True(!strings.Contains(msg, "error creating"))
			c.True(errors.Is(err, ErrNotFound))
		})
	}
}

// TestNoChildUpdateWithoutAPISupport checks that the services whose entries
// the API cannot PATCH (it answers notFound, and the entries have no active
// key) expose no Update and take no Active on Add.
func TestNoChildUpdateWithoutAPISupport(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeFor[*PrivacyBlocklistsService](),
		reflect.TypeFor[*PrivacyNativesService](),
		reflect.TypeFor[*SecurityTLDsService](),
	} {
		t.Run(typ.String(), func(t *testing.T) {
			_, ok := typ.MethodByName("Update")
			is.New(t).True(!ok) // the API has no PATCH for these entries
		})
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[AddPrivacyBlocklistsRequest](),
		reflect.TypeFor[AddPrivacyNativesRequest](),
		reflect.TypeFor[AddSecurityTLDsRequest](),
	} {
		t.Run(typ.String(), func(t *testing.T) {
			_, ok := typ.FieldByName("Active")
			is.New(t).True(!ok) // the entries have no active key
		})
	}
}
