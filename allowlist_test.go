package nextdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matryer/is"
)

func TestAllowlistCreate(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		_, err := w.Write([]byte(""))
		c.NoErr(err)
	}))

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	request := &CreateAllowlistRequest{
		ProfileID: "abc123",
		Allowlist: []*AllowlistEntry{
			{
				ID:     "duckduckgo.com",
				Active: true,
			},
			{
				ID:     "google.com",
				Active: false,
			},
		},
	}
	err = client.Allowlist.Create(ctx, request)

	c.NoErr(err)
}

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
			Active: false,
		},
		{
			ID:     "duckduckgo.com",
			Active: true,
		},
	}

	c.NoErr(err)
	c.Equal(list, want)
}

func TestAllowlistUpdate(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		_, err := w.Write([]byte(""))
		c.NoErr(err)
	}))

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	request := &UpdateAllowlistRequest{
		ProfileID: "abc123",
		ID:        "duckduckgo.com",
		Allowlist: &AllowlistEntry{
			Active: true,
		},
	}
	err = client.Allowlist.Update(ctx, request)

	c.NoErr(err)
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
