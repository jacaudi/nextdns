package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsLogs(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, `{"data":{"enabled":false,"drop":{"ip":false,"domain":false},"retention":7776000,"location":"us"}}`)

	logs, err := client.SettingsLogs.Get(t.Context(), &GetSettingsLogsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(*logs.Retention, Retention90d)
	c.Equal(*logs.Location, LogLocationUS)

	update := func() *SettingsLogs { return &SettingsLogs{Location: new(LogLocationCH)} }
	u := update()
	err = client.SettingsLogs.Update(t.Context(), &UpdateSettingsLogsRequest{ProfileID: "abc123", SettingsLogs: u})
	c.NoErr(err)
	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/settings/logs")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"location":"ch"}`))
	c.True(reflect.DeepEqual(u, update()))
}
