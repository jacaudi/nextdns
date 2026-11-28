package nextdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestParentalControlServicesDelete(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/parentalControl/services/tiktok")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	err = client.ParentalControlServices.Delete(context.Background(), &DeleteParentalControlServicesRequest{
		ProfileID: "abc123",
		ID:        "tiktok",
	})
	c.NoErr(err)
}

// liveServices is GET /profiles/:id/parentalControl/services as the API sends it.
const liveServices = `{"data":[{"id":"tiktok","website":"https://www.tiktok.com","recreation":true,"active":true}]}`

func TestParentalControlServicesUpdateSendsOnlySetFields(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, "")
	entry := func() *ParentalControlServiceEntry {
		return &ParentalControlServiceEntry{ID: "tiktok", Recreation: new(true), Website: new("https://www.tiktok.com")}
	}
	request := &UpdateParentalControlServicesRequest{ProfileID: "abc123", ID: "tiktok", ParentalControlServices: entry()}

	err := client.ParentalControlServices.Update(t.Context(), request)
	c.NoErr(err)

	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/parentalControl/services/tiktok")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"recreation":true}`))
	c.True(reflect.DeepEqual(request.ParentalControlServices, entry()))
}

func TestParentalControlServicesCreateStripsWebsite(t *testing.T) {
	client, got := recordServer(t, liveServices)
	list := func(t *testing.T) []*ParentalControlServiceEntry {
		t.Helper()
		entries, err := client.ParentalControlServices.List(t.Context(), &ListParentalControlServicesRequest{ProfileID: "abc123"})
		if err != nil {
			t.Fatal(err)
		}
		return entries
	}
	create := func(t *testing.T, entries []*ParentalControlServiceEntry, want string) {
		t.Helper()
		c := is.New(t)
		err := client.ParentalControlServices.Create(t.Context(), &CreateParentalControlServicesRequest{ProfileID: "abc123", ParentalControlServices: entries})
		c.NoErr(err)
		c.Equal(got.method, "PUT")
		c.Equal(got.path, "/profiles/abc123/parentalControl/services")
		c.Equal(decodeJSON(t, got.body), decodeJSON(t, want))
	}

	t.Run("listed_entries", func(t *testing.T) {
		entries := list(t)
		create(t, entries, `[{"id":"tiktok","recreation":true,"active":true}]`)
		is.New(t).True(reflect.DeepEqual(entries, list(t)))
	})
	t.Run("id_only", func(t *testing.T) {
		entries := []*ParentalControlServiceEntry{{ID: "tiktok"}}
		create(t, entries, `[{"id":"tiktok"}]`)
		is.New(t).True(reflect.DeepEqual(entries, []*ParentalControlServiceEntry{{ID: "tiktok"}}))
	})
}

func TestParentalControlServicesListDecodesLiveShape(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, liveServices)

	got, err := client.ParentalControlServices.List(t.Context(), &ListParentalControlServicesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(got), 1)
	c.Equal(got[0].ID, "tiktok")
	c.Equal(*got[0].Active, true)
	c.Equal(*got[0].Recreation, true)
	c.Equal(*got[0].Website, "https://www.tiktok.com")
}
