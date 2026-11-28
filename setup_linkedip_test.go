package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSetupLinkedIP(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, `{"data":{"servers":["192.0.2.10"],"ip":null,"ddns":null,"updateToken":"token0"}}`)

	linked, err := client.SetupLinkedIP.Get(t.Context(), &GetSetupLinkedIPRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.True(reflect.DeepEqual(linked, &SetupLinkedIP{Servers: []string{"192.0.2.10"}, UpdateToken: "token0"}))

	update := func() *SetupLinkedIP {
		return &SetupLinkedIP{Servers: []string{"192.0.2.10"}, IP: "192.0.2.1", DDNS: new("home.example.com"), UpdateToken: "token0"}
	}
	u := update()
	err = client.SetupLinkedIP.Update(t.Context(), &UpdateSetupLinkedIPRequest{ProfileID: "abc123", SetupLinkedIP: u})
	c.NoErr(err)
	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/setup/linkedip")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"ddns":"home.example.com"}`))
	c.True(reflect.DeepEqual(u, update()))
}
