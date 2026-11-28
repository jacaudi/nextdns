package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

// liveSecurity has every key GET /profiles/:id/security returns live,
// including the deprecated ones the SDK no longer decodes.
const liveSecurity = `{"data":{
	"threatIntelligenceFeeds":false,"aiThreatDetection":false,"googleSafeBrowsing":false,
	"cryptojacking":false,"dnsRebinding":false,"idnHomographs":false,"typosquatting":false,
	"dga":false,"nrd":false,"newlyActiveDomains":false,"algorithmicallyGeneratedDomains":false,
	"freeHostingDomains":false,"ddns":false,"tunnelingEndpoints":false,"dataDropServices":false,
	"residentialHosting":false,"untrustedCertificates":false,"fastFluxNetworks":false,
	"dnsDataExfiltration":false,"dnsPayloadDelivery":false,"decentralizedWebGateways":false,
	"highRiskTlds":false,"parking":false,"csam":false,"tlds":[]
}}`

func TestSecurityGetDecodesLiveShape(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, liveSecurity)

	got, err := client.Security.Get(t.Context(), &GetSecurityRequest{ProfileID: "abc123"})
	c.NoErr(err)

	v := reflect.ValueOf(got).Elem()
	c.Equal(v.NumField(), 20)
	for i := range v.NumField() {
		f := v.Field(i)
		if f.IsNil() {
			t.Errorf("%s is nil", v.Type().Field(i).Name)
			continue
		}
		c.Equal(f.Elem().Bool(), false)
	}
}

func TestSecurityUpdateSendsOnlySetFields(t *testing.T) {
	type testCase struct {
		name     string
		security *Security
		want     string
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{"one_field", &Security{AIThreatDetection: new(true)}, `{"aiThreatDetection":true}`},
			{"empty", &Security{}, `{}`},
			{"false_is_sent", &Security{HighRiskTLDs: new(false)}, `{"highRiskTlds":false}`},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			client, got := recordServer(t, "")

			err := client.Security.Update(t.Context(), &UpdateSecurityRequest{ProfileID: "abc123", Security: tt.security})
			c.NoErr(err)

			c.Equal(got.method, "PATCH")
			c.Equal(got.path, "/profiles/abc123/security")
			c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.want))
			c.True(reflect.DeepEqual(tt.security, tests()[i].security))
		})
	}
}
