package nextdns

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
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

// TestDebugLogRedactsUpdateToken checks that the reads whose response carries
// the linked-IP update token keep it out of the debug log.
func TestDebugLogRedactsUpdateToken(t *testing.T) {
	// loggedClient returns a client that logs at Debug into buf and whose
	// server answers every request with body.
	loggedClient := func(t *testing.T, body string) (*Client, *bytes.Buffer) {
		t.Helper()
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(ts.Close)
		logger, buf := debugLogger()
		client, err := New("k", WithBaseURL(ts.URL), WithLogger(logger))
		is.New(t).NoErr(err)
		return client, buf
	}

	t.Run("setup_linked_ip_get", func(t *testing.T) {
		c := is.New(t)
		client, buf := loggedClient(t, `{"data":{"servers":["192.0.2.10"],"ip":null,"ddns":null,"updateToken":"token0"}}`)
		linked, err := client.SetupLinkedIP.Get(t.Context(), &GetSetupLinkedIPRequest{ProfileID: "abc123"})
		c.NoErr(err)
		c.Equal(linked.UpdateToken, "token0") // the result still decodes
		c.True(!strings.Contains(buf.String(), "token0"))
	})

	t.Run("setup_linked_ip_update", func(t *testing.T) {
		c := is.New(t)
		client, buf := loggedClient(t, `{"data":{"servers":["192.0.2.10"],"ip":null,"ddns":null,"updateToken":"token0"}}`)
		err := client.SetupLinkedIP.Update(t.Context(), &UpdateSetupLinkedIPRequest{ProfileID: "abc123", SetupLinkedIP: &SetupLinkedIP{DDNS: new("home.example.com")}})
		c.NoErr(err)
		c.True(!strings.Contains(buf.String(), "token0"))
	})

	t.Run("setup_get", func(t *testing.T) {
		c := is.New(t)
		client, buf := loggedClient(t, profileFixturePart(t, "setup"))
		setup, err := client.Setup.Get(t.Context(), &GetSetupRequest{ProfileID: "abc123"})
		c.NoErr(err)
		c.Equal(setup.LinkedIP.UpdateToken, "token0") // the result still decodes
		c.True(!strings.Contains(buf.String(), "token0"))
	})

	t.Run("profile_get", func(t *testing.T) {
		c := is.New(t)
		client, buf := loggedClient(t, profileFixture)
		profile, err := client.Profiles.Get(t.Context(), &GetProfileRequest{ProfileID: "abc123"})
		c.NoErr(err)
		c.Equal(profile.Setup.LinkedIP.UpdateToken, "token0") // the result still decodes
		c.True(!strings.Contains(buf.String(), "token0"))
	})
}

// TestDecodeErrorRedactsUpdateTokenBody checks that a read whose response
// carries the update token keeps the body out of a decode error's Meta.
func TestDecodeErrorRedactsUpdateTokenBody(t *testing.T) {
	c := is.New(t)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"updateToken":"token0"`)) // truncated
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	_, err = client.SetupLinkedIP.Get(t.Context(), &GetSetupLinkedIPRequest{ProfileID: "abc123"})
	apiErr, ok := errors.AsType[*Error](err)
	c.True(ok)
	c.Equal(apiErr.Type, ErrorTypeMalformed)
	c.Equal(apiErr.Meta["body"], redacted)
}
