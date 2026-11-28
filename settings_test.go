package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsUpdateCSAM(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, profileFixturePart(t, "settings"))

	settings, err := client.Settings.Get(t.Context(), &GetSettingsRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(*settings.CSAM, true)

	update := func() *Settings { return &Settings{CSAM: new(true)} }
	u := update()
	err = client.Settings.Update(t.Context(), &UpdateSettingsRequest{ProfileID: "abc123", Settings: u})
	c.NoErr(err)
	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/settings")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"csam":true}`))
	c.True(reflect.DeepEqual(u, update()))
}
