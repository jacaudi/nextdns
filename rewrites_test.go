package nextdns

import (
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

	t.Run("create", func(t *testing.T) {
		c := is.New(t)
		var body []byte
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c.Equal(r.Method, "POST")
			c.Equal(r.URL.Path, "/profiles/abc123/rewrites")
			var err error
			body, err = io.ReadAll(r.Body)
			c.NoErr(err)
			_, err = w.Write([]byte(`{"data":` + rewriteJSON + `}`))
			c.NoErr(err)
		}))
		defer ts.Close()
		client, err := New("k", WithBaseURL(ts.URL))
		c.NoErr(err)
		rewrite := func() *Rewrite {
			return &Rewrite{ID: "r0", Type: "A", Name: new("a.example.com"), Content: new("192.0.2.1")}
		}
		rw := rewrite()

		id, err := client.Rewrites.Create(t.Context(), &CreateRewritesRequest{ProfileID: "abc123", Rewrites: rw})
		c.NoErr(err)

		c.Equal(id, "r1")
		c.Equal(decodeJSON(t, body), decodeJSON(t, `{"name":"a.example.com","content":"192.0.2.1"}`))
		c.True(reflect.DeepEqual(rw, rewrite()))
	})

	t.Run("list", func(t *testing.T) {
		c := is.New(t)
		client, _ := recordServer(t, `{"data":[`+rewriteJSON+`]}`)

		list, err := client.Rewrites.List(t.Context(), &ListRewritesRequest{ProfileID: "abc123"})
		c.NoErr(err)
		c.True(reflect.DeepEqual(list, []*Rewrite{{ID: "r1", Name: new("a.example.com"), Type: "A", Content: new("192.0.2.1")}}))
	})

	t.Run("delete", func(t *testing.T) {
		c := is.New(t)
		client, got := recordServer(t, "")

		err := client.Rewrites.Delete(t.Context(), &DeleteRewritesRequest{ProfileID: "abc123", ID: "r1"})
		c.NoErr(err)
		c.Equal(got.method, "DELETE")
		c.Equal(got.path, "/profiles/abc123/rewrites/r1")
	})
}
