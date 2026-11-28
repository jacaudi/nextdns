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

func TestSettingsGetDecodesCsam(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/settings")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"data":{
			"logs":{"enabled":true,"drop":{"ip":true,"domain":false},"retention":86400,"location":"ch"},
			"blockPage":{"enabled":true},
			"performance":{"ecs":true,"cacheBoost":true,"cnameFlattening":true},
			"bav":false,
			"web3":false,
			"csam":true
		}}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	settings, err := client.Settings.Get(context.Background(), &GetSettingsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.True(settings.Csam != nil)
	c.Equal(*settings.Csam, true)
}

// A PATCH must not send csam unless the caller set it: sending false would
// turn CSAM blocking off.
func TestSettingsUpdateSendsCsamOnlyWhenSet(t *testing.T) {
	off := false
	tests := []struct {
		name     string
		settings *Settings
		want     map[string]any
	}{
		{"unset", &Settings{Web3: true}, map[string]any{"web3": true, "bav": false}},
		{"set", &Settings{Csam: &off}, map[string]any{"web3": false, "bav": false, "csam": false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)

			var got map[string]any
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c.Equal(r.Method, http.MethodPatch)
				body, err := io.ReadAll(r.Body)
				c.NoErr(err)
				c.NoErr(json.Unmarshal(body, &got))
				w.WriteHeader(http.StatusNoContent)
			}))
			defer ts.Close()

			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)

			err = client.Settings.Update(context.Background(), &UpdateSettingsRequest{ProfileID: "abc123", Settings: tt.settings})
			c.NoErr(err)
			c.Equal(got, tt.want)
		})
	}
}
