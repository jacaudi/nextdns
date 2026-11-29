package nextdns

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestRewrites(t *testing.T) {
	// unobserved shape: the live probe's rewrites list was empty
	const rewriteJSON = `{"id":"r1","name":"a.example.com","type":"A","content":"192.0.2.1"}`

	type testCase struct {
		name               string
		resp               string   // the body served; "" answers 204
		in                 *Rewrite // Create rows: the value sent
		call               func(context.Context, *Client, *Rewrite) (any, error)
		method, path, body string // the request the server must see; body "" is not checked
		want               any
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{
				name: "create",
				resp: `{"data":` + rewriteJSON + `}`,
				in:   &Rewrite{ID: "r0", Type: "A", Name: new("a.example.com"), Content: new("192.0.2.1")},
				call: func(ctx context.Context, cl *Client, in *Rewrite) (any, error) {
					return cl.Rewrites.Create(ctx, &CreateRewritesRequest{ProfileID: "abc123", Rewrites: in})
				},
				method: "POST", path: "/profiles/abc123/rewrites", body: `{"name":"a.example.com","content":"192.0.2.1"}`,
				want: "r1",
			},
			{
				name: "list",
				resp: `{"data":[` + rewriteJSON + `]}`,
				call: func(ctx context.Context, cl *Client, _ *Rewrite) (any, error) {
					return cl.Rewrites.List(ctx, &ListRewritesRequest{ProfileID: "abc123"})
				},
				method: "GET", path: "/profiles/abc123/rewrites",
				want: []*Rewrite{{ID: "r1", Name: new("a.example.com"), Type: "A", Content: new("192.0.2.1")}},
			},
			{
				name: "delete",
				call: func(ctx context.Context, cl *Client, _ *Rewrite) (any, error) {
					return nil, cl.Rewrites.Delete(ctx, &DeleteRewritesRequest{ProfileID: "abc123", ID: "r1"})
				},
				method: "DELETE", path: "/profiles/abc123/rewrites/r1",
			},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			var got sent
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				got = sent{r.Method, r.URL.EscapedPath(), body}
				if tt.resp == "" {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				_, _ = w.Write([]byte(tt.resp))
			}))
			t.Cleanup(ts.Close)
			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)

			result, err := tt.call(t.Context(), client, tt.in)
			c.NoErr(err)
			c.Equal(got.method, tt.method)
			c.Equal(got.path, tt.path)
			if tt.body != "" {
				c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.body))
			}
			c.True(reflect.DeepEqual(result, tt.want))
			c.True(reflect.DeepEqual(tt.in, tests()[i].in))
		})
	}
}

func TestRewritesCreateRequiresData(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"null_data", http.StatusOK, `{"data":null}`},
		{"no_data", http.StatusOK, `{}`},
		{"bare_null", http.StatusOK, `null`},
		{"no_content", http.StatusNoContent, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(ts.Close)
			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)

			id, err := client.Rewrites.Create(t.Context(), &CreateRewritesRequest{ProfileID: "abc123", Rewrites: &Rewrite{Name: new("a.example.com"), Content: new("192.0.2.1")}})
			c.Equal(id, "")
			apiErr, ok := errors.AsType[*Error](err)
			c.True(ok)
			c.Equal(apiErr.Type, ErrorTypeMalformed)
		})
	}
}
