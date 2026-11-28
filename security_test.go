package nextdns

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matryer/is"
)

// liveSecurity has every key GET /profiles/:id/security returned live.
const liveSecurity = `{"data":{
	"threatIntelligenceFeeds":true,"aiThreatDetection":true,"googleSafeBrowsing":false,
	"cryptojacking":true,"dnsRebinding":true,"idnHomographs":false,"typosquatting":false,
	"dga":false,"nrd":false,"newlyActiveDomains":true,"algorithmicallyGeneratedDomains":true,
	"freeHostingDomains":true,"ddns":false,"tunnelingEndpoints":true,"dataDropServices":true,
	"residentialHosting":false,"untrustedCertificates":true,"fastFluxNetworks":true,
	"dnsDataExfiltration":true,"dnsPayloadDelivery":true,"decentralizedWebGateways":false,
	"highRiskTlds":true,"parking":true,"csam":true,"tlds":[]
}}`

func TestSecurityGetDecodesEveryLiveField(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.URL.Path, "/profiles/abc123/security")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(liveSecurity))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	got, err := client.Security.Get(context.Background(), &GetSecurityRequest{ProfileID: "abc123"})
	c.NoErr(err)

	on, off := true, false
	want := &Security{
		ThreatIntelligenceFeeds:         true,
		AiThreatDetection:               true,
		Cryptojacking:                   true,
		DNSRebinding:                    true,
		NewlyActiveDomains:              &on,
		AlgorithmicallyGeneratedDomains: &on,
		FreeHostingDomains:              &on,
		TunnelingEndpoints:              &on,
		DataDropServices:                &on,
		ResidentialHosting:              &off,
		UntrustedCertificates:           &on,
		FastFluxNetworks:                &on,
		DNSDataExfiltration:             &on,
		DNSPayloadDelivery:              &on,
		DecentralizedWebGateways:        &off,
		HighRiskTlds:                    &on,
		Parking:                         true,
		Csam:                            true,
		Tlds:                            []*SecurityTlds{},
	}
	c.Equal(got, want)
}

// Fields added after v0.14 are pointers with omitempty: an Update that leaves
// them nil must not send false and switch the protection off.
func TestSecurityUpdateOmitsUnsetNewFields(t *testing.T) {
	c := is.New(t)

	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		c.NoErr(err)
		c.NoErr(json.Unmarshal(body, &got))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	on := true
	err = client.Security.Update(context.Background(), &UpdateSecurityRequest{
		ProfileID: "abc123",
		Security:  &Security{HighRiskTlds: &on},
	})
	c.NoErr(err)

	c.Equal(got["highRiskTlds"], true)
	for _, key := range []string{
		"newlyActiveDomains", "algorithmicallyGeneratedDomains", "freeHostingDomains",
		"tunnelingEndpoints", "dataDropServices", "residentialHosting", "untrustedCertificates",
		"fastFluxNetworks", "dnsDataExfiltration", "dnsPayloadDelivery", "decentralizedWebGateways",
	} {
		if _, sent := got[key]; sent {
			t.Errorf("Update sent %q although the caller left it nil", key)
		}
	}
}
