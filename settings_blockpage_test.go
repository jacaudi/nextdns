package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsBlockPage(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, `{"data":{"enabled":false}}`)

	page, err := client.SettingsBlockPage.Get(t.Context(), &GetSettingsBlockPageRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(*page.Enabled, false)

	update := func() *SettingsBlockPage { return &SettingsBlockPage{Enabled: new(true)} }
	u := update()
	err = client.SettingsBlockPage.Update(t.Context(), &UpdateSettingsBlockPageRequest{ProfileID: "abc123", SettingsBlockPage: u})
	c.NoErr(err)
	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/settings/blockPage")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"enabled":true}`))
	c.True(reflect.DeepEqual(u, update()))
}
