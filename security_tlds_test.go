package nextdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSecurityTLDsAdd(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "POST")
		c.Equal(r.URL.Path, "/profiles/abc123/security/tlds")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"id": "xyz"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	err = client.SecurityTLDs.Add(ctx, &AddSecurityTLDsRequest{
		ProfileID: "abc123",
		ID:        "xyz",
	})

	c.NoErr(err)
}

func TestSecurityTLDsCreate(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, "")
	tlds := func() []*SecurityTLD { return []*SecurityTLD{{ID: "zip"}} }
	request := &CreateSecurityTLDsRequest{ProfileID: "abc123", SecurityTLDs: tlds()}

	err := client.SecurityTLDs.Create(t.Context(), request)
	c.NoErr(err)

	c.Equal(got.method, "PUT")
	c.Equal(got.path, "/profiles/abc123/security/tlds")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `[{"id":"zip"}]`))
	c.True(reflect.DeepEqual(request.SecurityTLDs, tlds()))
}

func TestSecurityTLDsUpdate(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "PATCH")
		c.Equal(r.URL.Path, "/profiles/abc123/security/tlds/xyz")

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
	err = client.SecurityTLDs.Update(ctx, &UpdateSecurityTLDsRequest{
		ProfileID: "abc123",
		TLDID:     "xyz",
		Active:    &active,
	})

	c.NoErr(err)
}

func TestSecurityTLDsDelete(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/security/tlds/xyz")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	err = client.SecurityTLDs.Delete(ctx, &DeleteSecurityTLDsRequest{
		ProfileID: "abc123",
		TLDID:     "xyz",
	})

	c.NoErr(err)
}
