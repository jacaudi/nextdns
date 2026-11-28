package nextdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestAllowlistGet(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		out := `{"data":[{"id":"google.com","active":false},{"id":"duckduckgo.com","active":true}]}`
		_, err := w.Write([]byte(out))
		c.NoErr(err)
	}))

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()

	list, err := client.Allowlist.List(ctx, &ListAllowlistRequest{
		ProfileID: "abc123",
	})
	want := []*AllowlistEntry{
		{
			ID:     "google.com",
			Active: new(false),
		},
		{
			ID:     "duckduckgo.com",
			Active: new(true),
		},
	}

	c.NoErr(err)
	c.Equal(list, want)
}

func TestAllowlistDelete(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/allowlist/example.com")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	err = client.Allowlist.Delete(ctx, &DeleteAllowlistRequest{
		ProfileID: "abc123",
		ID:        "example.com",
	})

	c.NoErr(err)
}

func TestAllowlistAdd(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "POST")
		c.Equal(r.URL.Path, "/profiles/abc123/allowlist")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"id": "example.com"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	active := true
	err = client.Allowlist.Add(ctx, &AddAllowlistRequest{
		ProfileID: "abc123",
		ID:        "example.com",
		Active:    &active,
	})

	c.NoErr(err)
}

func TestAllowlistWrites(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		c := is.New(t)
		client, got := recordServer(t, "")
		entries := func() []*AllowlistEntry { return []*AllowlistEntry{{ID: "zip"}} }
		e := entries()

		err := client.Allowlist.Create(t.Context(), &CreateAllowlistRequest{ProfileID: "abc123", Allowlist: e})
		c.NoErr(err)
		c.Equal(got.method, "PUT")
		c.Equal(got.path, "/profiles/abc123/allowlist")
		c.Equal(decodeJSON(t, got.body), decodeJSON(t, `[{"id":"zip"}]`))
		c.True(reflect.DeepEqual(e, entries()))
	})

	t.Run("update", func(t *testing.T) {
		c := is.New(t)
		client, got := recordServer(t, "")
		entry := func() *AllowlistEntry { return &AllowlistEntry{ID: "zip", Active: new(false)} }
		e := entry()

		err := client.Allowlist.Update(t.Context(), &UpdateAllowlistRequest{ProfileID: "abc123", ID: "zip", Allowlist: e})
		c.NoErr(err)
		c.Equal(got.method, "PATCH")
		c.Equal(got.path, "/profiles/abc123/allowlist/zip")
		c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"active":false}`))
		c.True(reflect.DeepEqual(e, entry()))
	})
}
