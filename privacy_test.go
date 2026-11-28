package nextdns

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matryer/is"
)

func TestPrivacyGetDecodesLiveFields(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/privacy")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"data":{
			"blocklists":[
				{"id":"nextdns-recommended","name":"NextDNS Ads & Trackers Blocklist","website":"https://github.com/nextdns/blocklists","description":"Blocks ads and trackers.","entries":131000,"updatedOn":"2026-11-27T10:00:00.000Z"},
				{"id":"oisd","name":null,"website":null,"description":"Blocks domains listed by OISD.","entries":50000,"updatedOn":"2026-11-26T08:00:00.000Z"}
			],
			"natives":[{"id":"apple"}],
			"disguisedTrackers":true,
			"rotatingAdDomains":true,
			"allowAffiliate":false
		}}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	got, err := client.Privacy.Get(context.Background(), &GetPrivacyRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.True(got.RotatingAdDomains != nil)
	c.Equal(*got.RotatingAdDomains, true)
	c.Equal(got.Blocklists[0].Description, "Blocks ads and trackers.")
	c.Equal(got.Blocklists[1].Name, "") // null name decodes as empty
}

func TestPrivacyUpdateOmitsUnsetRotatingAdDomains(t *testing.T) {
	c := is.New(t)

	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		c.NoErr(err)
		c.NoErr(json.Unmarshal(body, &got))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	err = client.Privacy.Update(context.Background(), &UpdatePrivacyRequest{
		ProfileID: "abc123",
		Privacy:   &Privacy{DisguisedTrackers: true},
	})
	c.NoErr(err)
	c.Equal(got, map[string]any{"disguisedTrackers": true, "allowAffiliate": false})
}
