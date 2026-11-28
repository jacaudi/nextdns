package nextdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestParentalControlCategoriesDelete(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "DELETE")
		c.Equal(r.URL.Path, "/profiles/abc123/parentalControl/categories/gambling")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	err = client.ParentalControlCategories.Delete(context.Background(), &DeleteParentalControlCategoriesRequest{
		ProfileID: "abc123",
		ID:        "gambling",
	})
	c.NoErr(err)
}

func TestParentalControlCategoriesUpdateSendsOnlySetFields(t *testing.T) {
	type testCase struct {
		name  string
		entry *ParentalControlCategoryEntry
		want  string
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{"no_id", &ParentalControlCategoryEntry{Active: new(false)}, `{"active":false}`},
			{"id_not_sent", &ParentalControlCategoryEntry{ID: "gambling", Active: new(false)}, `{"active":false}`},
			{"nil_entry", nil, `null`},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			client, got := recordServer(t, "")
			request := &UpdateParentalControlCategoriesRequest{ProfileID: "abc123", ID: "gambling", ParentalControlCategories: tt.entry}

			err := client.ParentalControlCategories.Update(t.Context(), request)
			c.NoErr(err)

			c.Equal(got.method, "PATCH")
			c.Equal(got.path, "/profiles/abc123/parentalControl/categories/gambling")
			c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.want))
			c.True(reflect.DeepEqual(tt.entry, tests()[i].entry))
		})
	}
}

func TestParentalControlCategoriesListDecodesLiveShape(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, `{"data":[{"id":"gambling","recreation":false,"active":true}]}`)

	got, err := client.ParentalControlCategories.List(t.Context(), &ListParentalControlCategoriesRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(got), 1)
	c.Equal(got[0].ID, "gambling")
	c.Equal(*got[0].Active, true)
	c.Equal(*got[0].Recreation, false)
}
