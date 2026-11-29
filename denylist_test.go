package nextdns

import (
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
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

	ctx := t.Context()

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

	ctx := t.Context()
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

	ctx := t.Context()
	err = client.Denylist.Add(ctx, &AddDenylistRequest{
		ProfileID: "abc123",
		ID:        "malware.com",
		Active:    new(true),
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

// TestDenylistAllowlistStayInStep fails when denylist.go and allowlist.go
// differ in more than their noun, so a change to one is made to both.
func TestDenylistAllowlistStayInStep(t *testing.T) {
	c := is.New(t)
	source := func(name string, r *strings.Replacer) []string {
		b, err := os.ReadFile(name)
		c.NoErr(err)
		_, body, _ := strings.Cut(string(b), "\n") // line 1 is each file's own nolint reason
		out, err := format.Source([]byte(r.Replace(body)))
		c.NoErr(err)
		return strings.Split(string(out), "\n")
	}
	deny := source("denylist.go", strings.NewReplacer(" a denylist", " an allowlist", "Denylist", "Allowlist", "denylist", "allowlist"))
	allow := source("allowlist.go", strings.NewReplacer())
	for i := range min(len(deny), len(allow)) {
		c.Equal(fmt.Sprintf("%d: %s", i+2, deny[i]), fmt.Sprintf("%d: %s", i+2, allow[i])) // denylist.go and allowlist.go must change together
	}
	c.Equal(len(deny), len(allow))
}
