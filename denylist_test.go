package nextdns

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestDenylistGet(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		out := `{"data":[{"id":"whatsapp.net","active":true},{"id":"apple.com","active":false}]}`
		_, err := w.Write([]byte(out))
		c.NoErr(err)
	}))

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()

	list, err := client.Denylist.List(ctx, &ListDenylistRequest{
		ProfileID: "abc123",
	})
	want := []*DenylistEntry{
		{
			ID:     "whatsapp.net",
			Active: new(true),
		},
		{
			ID:     "apple.com",
			Active: new(false),
		},
	}

	c.NoErr(err)
	c.Equal(list, want)
}

func TestDenylistDelete(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/denylist/malware.com")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	err = client.Denylist.Delete(ctx, &DeleteDenylistRequest{
		ProfileID: "abc123",
		ID:        "malware.com",
	})

	c.NoErr(err)
}

func TestDenylistAdd(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "POST")
		c.Equal(r.URL.Path, "/profiles/abc123/denylist")

		body, err := io.ReadAll(r.Body)
		c.NoErr(err)
		var got map[string]any
		c.NoErr(json.Unmarshal(body, &got))
		c.Equal(got["id"], "malware.com")
		c.Equal(got["active"], true)
		// ProfileID is path-bound and must not leak into the JSON body.
		_, profileIDPresent := got["ProfileID"]
		c.Equal(profileIDPresent, false)

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"id": "malware.com"}}`
		_, err = w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	active := true
	err = client.Denylist.Add(ctx, &AddDenylistRequest{
		ProfileID: "abc123",
		ID:        "malware.com",
		Active:    &active,
	})

	c.NoErr(err)
}

func TestDenylistWrites(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		c := is.New(t)
		client, got := recordServer(t, "")
		entries := func() []*DenylistEntry { return []*DenylistEntry{{ID: "zip"}} }
		e := entries()

		err := client.Denylist.Create(t.Context(), &CreateDenylistRequest{ProfileID: "abc123", Denylist: e})
		c.NoErr(err)
		c.Equal(got.method, "PUT")
		c.Equal(got.path, "/profiles/abc123/denylist")
		c.Equal(decodeJSON(t, got.body), decodeJSON(t, `[{"id":"zip"}]`))
		c.True(reflect.DeepEqual(e, entries()))
	})

	t.Run("update", func(t *testing.T) {
		c := is.New(t)
		client, got := recordServer(t, "")
		entry := func() *DenylistEntry { return &DenylistEntry{ID: "zip", Active: new(false)} }
		e := entry()

		err := client.Denylist.Update(t.Context(), &UpdateDenylistRequest{ProfileID: "abc123", ID: "zip", Denylist: e})
		c.NoErr(err)
		c.Equal(got.method, "PATCH")
		c.Equal(got.path, "/profiles/abc123/denylist/zip")
		c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"active":false}`))
		c.True(reflect.DeepEqual(e, entry()))
	})
}
