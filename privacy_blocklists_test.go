package nextdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestPrivacyBlocklistsAdd(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "POST")
		c.Equal(r.URL.Path, "/profiles/abc123/privacy/blocklists")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"id": "nextdns-recommended"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	err = client.PrivacyBlocklists.Add(ctx, &AddPrivacyBlocklistsRequest{
		ProfileID: "abc123",
		ID:        "nextdns-recommended",
	})

	c.NoErr(err)
}

func TestPrivacyBlocklistsUpdate(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "PATCH")
		c.Equal(r.URL.Path, "/profiles/abc123/privacy/blocklists/nextdns-recommended")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	active := false
	err = client.PrivacyBlocklists.Update(ctx, &UpdatePrivacyBlocklistsRequest{
		ProfileID:   "abc123",
		BlocklistID: "nextdns-recommended",
		Active:      &active,
	})

	c.NoErr(err)
}

func TestPrivacyBlocklistsDelete(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/privacy/blocklists/nextdns-recommended")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	err = client.PrivacyBlocklists.Delete(ctx, &DeletePrivacyBlocklistsRequest{
		ProfileID:   "abc123",
		BlocklistID: "nextdns-recommended",
	})

	c.NoErr(err)
}

func TestPrivacyBlocklistsCreateStripsReadOnly(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, "")
	request := &CreatePrivacyBlocklistsRequest{ProfileID: "abc123", PrivacyBlocklists: privacyFixture().Blocklists}

	err := client.PrivacyBlocklists.Create(t.Context(), request)
	c.NoErr(err)

	c.Equal(got.method, "PUT")
	c.Equal(got.path, "/profiles/abc123/privacy/blocklists")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `[{"id":"oisd"}]`))
	c.True(reflect.DeepEqual(request.PrivacyBlocklists, privacyFixture().Blocklists))
}

func TestPrivacyBlocklistsListDecodesNulls(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, `{"data":[{"id":"x","name":null,"website":null,"entries":10,"updatedOn":"2026-11-01T00:00:00.000Z","description":"d"}]}`)

	got, err := client.PrivacyBlocklists.List(t.Context(), &ListPrivacyBlocklistsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.True(got[0].Name == nil)
	c.True(got[0].Website == nil)
	c.Equal(got[0].Entries, 10)
}
