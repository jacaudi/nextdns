package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsBlockPage(t *testing.T) {
	type testCase struct {
		name     string
		getBody  string             // Get rows: the body served
		want     *SettingsBlockPage // Get rows: the decoded value
		update   *SettingsBlockPage // Update rows: the value sent; nil for a Get row
		wantBody string             // Update rows: the body the server must see
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{name: "get", getBody: `{"data":{"enabled":false}}`, want: &SettingsBlockPage{Enabled: new(false)}},
			{name: "update_enabled", update: &SettingsBlockPage{Enabled: new(true)}, wantBody: `{"enabled":true}`},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			client, got := recordServer(t, tt.getBody)
			if tt.update == nil {
				page, err := client.SettingsBlockPage.Get(t.Context(), &GetSettingsBlockPageRequest{ProfileID: "abc123"})
				c.NoErr(err)
				c.True(reflect.DeepEqual(page, tt.want))
				return
			}

			err := client.SettingsBlockPage.Update(t.Context(), &UpdateSettingsBlockPageRequest{ProfileID: "abc123", SettingsBlockPage: tt.update})
			c.NoErr(err)
			c.Equal(got.method, "PATCH")
			c.Equal(got.path, "/profiles/abc123/settings/blockPage")
			c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.wantBody))
			c.True(reflect.DeepEqual(tt.update, tests()[i].update))
		})
	}
}
