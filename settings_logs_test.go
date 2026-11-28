package nextdns

import (
	"testing"

	"github.com/matryer/is"
)

const settingsLogsFixture = `{"data":{"enabled":false,"drop":{"ip":false,"domain":false},"retention":7776000,"location":"us"}}`

func TestSettingsLogsLocation(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, settingsLogsFixture)

	logs, err := client.SettingsLogs.Get(t.Context(), &GetSettingsLogsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(logs.Location, LogLocationUS)
}
