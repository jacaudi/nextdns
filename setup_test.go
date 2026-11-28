package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSetupGetDecodesLiveShape(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, profileFixturePart(t, "setup"))

	setup, err := client.Setup.Get(t.Context(), &GetSetupRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(setup.IPv4), 0)
	setup.IPv4 = nil // the API sends "ipv4":[]; only its emptiness matters
	c.True(reflect.DeepEqual(setup, &Setup{
		IPv6:     []string{"2001:db8::1"},
		LinkedIP: &SetupLinkedIP{Servers: []string{"192.0.2.10"}, UpdateToken: "token0"},
		DNSCrypt: "sdns://x",
	}))
}
