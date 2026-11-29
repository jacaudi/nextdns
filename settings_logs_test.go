package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsLogs(t *testing.T) {
	type testCase struct {
		name     string
		getBody  string        // Get rows: the body served
		want     *SettingsLogs // Get rows: the decoded value
		update   *SettingsLogs // Update rows: the value sent; nil for a Get row
		wantBody string        // Update rows: the body the server must see
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{
				name:    "get",
				getBody: `{"data":{"enabled":false,"drop":{"ip":false,"domain":false},"retention":7776000,"location":"us"}}`,
				want: &SettingsLogs{
					Enabled:   new(false),
					Drop:      &SettingsLogsDrop{IP: new(false), Domain: new(false)},
					Retention: new(Retention90d),
					Location:  new(LogLocationUS),
				},
			},
			{name: "update_location", update: &SettingsLogs{Location: new(LogLocationCH)}, wantBody: `{"location":"ch"}`},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			client, got := recordServer(t, tt.getBody)
			if tt.update == nil {
				logs, err := client.SettingsLogs.Get(t.Context(), &GetSettingsLogsRequest{ProfileID: "abc123"})
				c.NoErr(err)
				c.True(reflect.DeepEqual(logs, tt.want))
				return
			}

			err := client.SettingsLogs.Update(t.Context(), &UpdateSettingsLogsRequest{ProfileID: "abc123", SettingsLogs: tt.update})
			c.NoErr(err)
			c.Equal(got.method, "PATCH")
			c.Equal(got.path, "/profiles/abc123/settings/logs")
			c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.wantBody))
			c.True(reflect.DeepEqual(tt.update, tests()[i].update))
		})
	}
}
