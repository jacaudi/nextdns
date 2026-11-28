package nextdns

import (
	"testing"

	"github.com/matryer/is"
)

func TestSetupGetDecodesLiveShape(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, profileFixturePart(t, "setup"))

	setup, err := client.Setup.Get(t.Context(), &GetSetupRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(setup.IPv4), 0)
	c.Equal(setup.IPv6[0], "2001:db8::1")
	c.Equal(setup.DNSCrypt, "sdns://x")
}
