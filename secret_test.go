package nextdns

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestSecretString(t *testing.T) {
	c := is.New(t)
	s := Secret("supersecret")
	c.Equal(s.String(), "****")
	c.Equal(fmt.Sprintf("%v", s), "****")
	c.Equal(fmt.Sprintf("[%s]", s), "[****]")
}

func TestSecretMarshalJSON(t *testing.T) {
	c := is.New(t)
	s := Secret("supersecret")
	b, err := json.Marshal(s)
	c.NoErr(err)
	c.Equal(string(b), `"****"`)
}

func TestSecretMarshalText(t *testing.T) {
	c := is.New(t)
	s := Secret("supersecret")
	b, err := s.MarshalText()
	c.NoErr(err)
	c.Equal(string(b), "****")
}

func TestSecretExpose(t *testing.T) {
	c := is.New(t)
	s := Secret("supersecret")
	c.Equal(s.Expose(), "supersecret")
}

func TestSecretFormatRedactsAllVerbs(t *testing.T) {
	c := is.New(t)
	s := Secret("supersecret")

	// Stringer path (already covered by TestSecretString) — keep.
	c.Equal(fmt.Sprintf("%v", s), "****")
	c.Equal(fmt.Sprintf("%s", s), "****")

	// New: Format must intercept Go-syntax and wrong-verb paths too.
	c.Equal(fmt.Sprintf("%#v", s), "****") // was "supersecret" pre-fix
	c.Equal(fmt.Sprintf("%q", s), "****")
	c.Equal(fmt.Sprintf("%d", s), "****") // was "%!d(nextdns.Secret=supersecret)"
	c.Equal(fmt.Sprintf("%x", s), "****")

	// Struct-embedded path — common when a config struct is formatted with %#v.
	type Container struct{ Key Secret }
	out := fmt.Sprintf("%#v", Container{Key: s})
	c.True(strings.Contains(out, "****"))
	c.True(!strings.Contains(out, "supersecret"))

	// fmt's %T/%p carve-out: these bypass fmt.Formatter per the fmt package
	// contract. Documented here so any future fmt-package change is visible.
	//
	// %T prints the Go type name only — safe, no leak.
	c.Equal(fmt.Sprintf("%T", s), "nextdns.Secret")
	// %p on a value-typed Secret produces fmt's bad-verb diagnostic with the
	// raw value embedded. This assertion documents the *current* behavior — it
	// is NOT regression protection. If Go's fmt package ever routes %p through
	// Formatter, this test will fail and force a re-evaluation of the
	// Format method and the doc comment in secret.go.
	c.True(strings.Contains(fmt.Sprintf("%p", s), "supersecret"))

	// An error message built with %v must not leak.
	msg := fmt.Sprintf("api key invalid: %v", s)
	c.True(strings.Contains(msg, "****"))
	c.True(!strings.Contains(msg, "supersecret"))
}

func TestSecretLogValue(t *testing.T) {
	c := is.New(t)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("x", "key", Secret("hunter2"))
	c.Equal(Secret("x").LogValue().String(), "****")
	c.True(strings.Contains(buf.String(), `"****"`))
	c.True(!strings.Contains(buf.String(), "hunter2"))
}

func TestAuthTransportRedacts(t *testing.T) {
	c := is.New(t)

	tr := &authTransport{apiKey: "hunter2", trustedHost: "h"}
	out := fmt.Sprintf("%v|%+v|%#v|%s", tr, tr, tr, tr)
	c.True(!strings.Contains(out, "hunter2"))

	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", slog.Any("t", tr))
	c.True(!strings.Contains(buf.String(), "hunter2"))
	c.True(strings.Contains(out+buf.String(), "authTransport{apiKey:****}"))
	c.Equal(tr.LogValue().String(), "authTransport{apiKey:****}")
}

func TestNewNilTransportUsesSDKTransport(t *testing.T) {
	c := is.New(t)

	client, err := New("k", WithHTTPClient(&http.Client{}))
	c.NoErr(err)
	tr, ok := client.client.Transport.(*authTransport).rt.(*http.Transport)
	c.True(ok)
	c.True(tr.TLSClientConfig != nil)
	c.Equal(tr.TLSClientConfig.MinVersion, uint16(tls.VersionTLS13))
}
