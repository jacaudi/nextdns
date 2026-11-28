package nextdns

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestPrivacyGetDecodesLiveFields(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, `{"data":{
		"blocklists":[
			{"id":"nextdns-recommended","name":"NextDNS Ads & Trackers Blocklist","website":"https://github.com/nextdns/blocklists","description":"Blocks ads and trackers.","entries":131000,"updatedOn":"2026-11-27T10:00:00.000Z"},
			{"id":"oisd","name":null,"website":null,"description":"Blocks domains listed by OISD.","entries":50000,"updatedOn":"2026-11-26T08:00:00.000Z"}
		],
		"natives":[{"id":"apple"}],
		"disguisedTrackers":true,
		"rotatingAdDomains":true,
		"allowAffiliate":false
	}}`)

	got, err := client.Privacy.Get(t.Context(), &GetPrivacyRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(*got.RotatingAdDomains, true)
	c.Equal(*got.AllowAffiliate, false)
	c.Equal(got.Blocklists[0].Description, "Blocks ads and trackers.")
	c.True(got.Blocklists[1].Name == nil)
}

// privacyFixture returns a Privacy carrying every read-only blocklist field.
func privacyFixture() *Privacy {
	ts := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	return &Privacy{
		DisguisedTrackers: new(true),
		Blocklists:        []*PrivacyBlocklist{{ID: "oisd", Name: new("OISD"), Website: new("https://oisd.nl"), Entries: 5, UpdatedOn: &ts, Description: "d"}},
		Natives:           []*PrivacyNative{{ID: "apple"}},
	}
}

func TestPrivacyUpdateStripsReadOnly(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, "")
	privacy := privacyFixture()

	err := client.Privacy.Update(t.Context(), &UpdatePrivacyRequest{ProfileID: "abc123", Privacy: privacy})
	c.NoErr(err)

	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/privacy")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"blocklists":[{"id":"oisd"}],"natives":[{"id":"apple"}],"disguisedTrackers":true}`))
	c.True(reflect.DeepEqual(privacy, privacyFixture()))
}

func TestPrivacyUpdateSharedValueConcurrent(t *testing.T) {
	c := is.New(t)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)
	privacy := privacyFixture()

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 20 {
				if err := client.Privacy.Update(t.Context(), &UpdatePrivacyRequest{ProfileID: "abc123", Privacy: privacy}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()

	c.True(reflect.DeepEqual(privacy, privacyFixture()))
}
