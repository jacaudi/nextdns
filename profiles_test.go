package nextdns

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestProfilesListSendsNoQuery(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles")
		c.Equal(r.URL.RawQuery, "")
		_, err := w.Write([]byte(`{"data":[{"id":"abc123","fingerprint":"fp0","role":"owner","name":"Home"}]}`))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	response, err := client.Profiles.List(t.Context(), &ListProfileRequest{})
	c.NoErr(err)
	c.Equal(len(response.Profiles), 1)
	c.Equal(*response.Profiles[0], ProfileSummary{ID: "abc123", Fingerprint: "fp0", Name: "Home", Role: ProfileRoleOwner})
}

func TestProfilesGet(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"name": "My Profile", "fingerprint": "fp04d207c439ee4858"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	profile, err := client.Profiles.Get(ctx, &GetProfileRequest{ProfileID: "abc123"})

	c.NoErr(err)
	c.Equal(*profile.Name, "My Profile")
	c.Equal(profile.Fingerprint, "fp04d207c439ee4858")
}

func TestProfilesListNilRequest(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": []}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	response, err := client.Profiles.List(ctx, nil)

	c.NoErr(err)
	c.Equal(len(response.Profiles), 0)
}

func TestProfilesGetReturnsID(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"id": "abc123", "name": "My Profile", "fingerprint": "fp04d207c439ee4858"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := t.Context()
	profile, err := client.Profiles.Get(ctx, &GetProfileRequest{ProfileID: "abc123"})

	c.NoErr(err)
	c.Equal(profile.ID, "abc123")
	c.Equal(*profile.Name, "My Profile")
}

func TestProfilesUpdateOmitsIDFromBody(t *testing.T) {
	c := is.New(t)

	var bodyKeys map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &bodyKeys)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	// Get-mutate-Update pattern: ID is populated from a previous Get.
	err = client.Profiles.Update(t.Context(), &UpdateProfileRequest{
		ProfileID: "abc",
		Profile: &Profile{
			ID:   "abc", // populated by Get
			Name: new("new"),
		},
	})
	c.NoErr(err)

	_, hasID := bodyKeys["id"]
	c.True(!hasID) // body must NOT contain "id"
}

// profileFixture is the live shape of GET /profiles/{id}, with placeholder
// values.
// unobserved shape: the live probe's rewrites list was empty; the one rewrite is assumed.
const profileFixture = `{"data":{"id":"abc123","fingerprint":"fp0","name":"Home","setup":{"ipv4":[],"ipv6":["2001:db8::1"],"linkedIp":{"servers":["192.0.2.10"],"ip":null,"ddns":null,"updateToken":"token0"},"dnscrypt":"sdns://x"},"security":{"threatIntelligenceFeeds":true,"aiThreatDetection":true,"googleSafeBrowsing":false,"cryptojacking":true,"dnsRebinding":true,"idnHomographs":false,"typosquatting":false,"dga":false,"nrd":false,"newlyActiveDomains":false,"algorithmicallyGeneratedDomains":false,"freeHostingDomains":false,"ddns":false,"tunnelingEndpoints":false,"dataDropServices":false,"residentialHosting":false,"untrustedCertificates":false,"fastFluxNetworks":false,"dnsDataExfiltration":false,"dnsPayloadDelivery":false,"decentralizedWebGateways":false,"highRiskTlds":false,"parking":true,"csam":true,"tlds":[{"id":"zip"}]},"privacy":{"disguisedTrackers":true,"rotatingAdDomains":false,"allowAffiliate":false,"blocklists":[{"id":"oisd","name":"OISD","website":"https://oisd.nl","entries":10,"updatedOn":"2026-11-01T00:00:00.000Z","description":"d"}],"natives":[{"id":"apple"}]},"parentalControl":{"safeSearch":false,"youtubeRestrictedMode":false,"blockBypass":false,"services":[{"id":"tiktok","website":"https://www.tiktok.com","recreation":true,"active":true}],"categories":[{"id":"gambling","recreation":false,"active":true}],"recreation":{"times":{},"timezone":null}},"settings":{"logs":{"enabled":true,"drop":{"ip":false,"domain":false},"retention":7776000,"location":"us"},"blockPage":{"enabled":false},"performance":{"ecs":true,"cacheBoost":false,"cnameFlattening":true},"bav":false,"web3":false,"csam":true},"denylist":[{"id":"zip","active":true}],"allowlist":[{"id":"example.org","active":false}],"rewrites":[{"id":"r0","name":"a.example.com","type":"A","content":"192.0.2.1"}]}}`

// profileFixturePart returns profileFixture's key object wrapped as a
// {"data":…} response.
func profileFixturePart(t *testing.T, key string) string {
	t.Helper()
	var v struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(profileFixture), &v); err != nil {
		t.Fatal(err)
	}
	return `{"data":` + string(v.Data[key]) + `}`
}

func TestProfileUpdateRoundTripSendsOnlyWritableKeys(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, profileFixture)
	get := func() *Profile {
		p, err := client.Profiles.Get(t.Context(), &GetProfileRequest{ProfileID: "abc123"})
		c.NoErr(err)
		p.Name = new("Office")
		return p
	}
	p := get()

	err := client.Profiles.Update(t.Context(), &UpdateProfileRequest{ProfileID: "abc123", Profile: p})
	c.NoErr(err)

	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123")
	var body map[string]json.RawMessage
	c.NoErr(json.Unmarshal(got.body, &body))
	object := func(key string) map[string]any {
		var m map[string]any
		c.NoErr(json.Unmarshal(body[key], &m))
		return m
	}
	c.Equal(slices.Sorted(maps.Keys(body)), []string{"allowlist", "denylist", "name", "parentalControl", "privacy", "security", "settings"})
	c.Equal(object("privacy")["blocklists"], decodeJSON(t, `[{"id":"oisd"}]`))
	c.Equal(object("parentalControl")["services"], decodeJSON(t, `[{"id":"tiktok","recreation":true,"active":true}]`))
	security := object("security")
	for _, k := range []string{"idnHomographs", "typosquatting", "dga", "csam", "tlds"} {
		_, ok := security[k]
		c.True(!ok) // k is not a writable security field
	}
	c.Equal(object("settings")["csam"], true)
	c.True(reflect.DeepEqual(p, get()))
}

func TestProfileUpdateSparse(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, "")
	profile := func() *Profile {
		return &Profile{Settings: &Settings{Logs: &SettingsLogs{Location: new(LogLocationCH)}}}
	}
	p := profile()

	err := client.Profiles.Update(t.Context(), &UpdateProfileRequest{ProfileID: "abc123", Profile: p})
	c.NoErr(err)

	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"settings":{"logs":{"location":"ch"}}}`))
	c.True(reflect.DeepEqual(p, profile()))
}

// TestProfileRoundTripWithoutRewrites checks a whole Get → Update round trip
// against a fake that rejects rewrites in a profile body, as the API does.
func TestProfileRoundTripWithoutRewrites(t *testing.T) {
	c := is.New(t)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(profileFixture))
			return
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err) // not FailNow: this runs off the test goroutine
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if _, ok := body["rewrites"]; ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"code":"extraneous","source":{"pointer":"/rewrites"}}]}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(ts.Close)
	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	p, err := client.Profiles.Get(t.Context(), &GetProfileRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(len(p.Rewrites), 1) // rewrites still decode on read

	c.NoErr(client.Profiles.Update(t.Context(), &UpdateProfileRequest{ProfileID: "abc123", Profile: p}))
}

func TestCreateProfileRequestHasNoRewrites(t *testing.T) {
	_, ok := reflect.TypeFor[CreateProfileRequest]().FieldByName("Rewrites")
	is.New(t).True(!ok) // the API rejects rewrites in a profile body
}

func TestProfileCreateSendsOnlySetFields(t *testing.T) {
	type testCase struct {
		name    string
		request *CreateProfileRequest
		want    string
	}
	tests := func() []testCase {
		return []testCase{
			{"name", &CreateProfileRequest{Name: new("x")}, `{"name":"x"}`},
			{"denylist", &CreateProfileRequest{Name: new("x"), Denylist: []*DenylistEntry{{ID: "zip"}}}, `{"name":"x","denylist":[{"id":"zip"}]}`},
			{"write_forms", &CreateProfileRequest{
				Name:            new("x"),
				Privacy:         &Privacy{Blocklists: []*PrivacyBlocklist{{ID: "oisd", Name: new("OISD")}}},
				ParentalControl: &ParentalControl{Services: []*ParentalControlServiceEntry{{ID: "tiktok", Active: new(true), Website: new("https://www.tiktok.com")}}},
			}, `{"name":"x","privacy":{"blocklists":[{"id":"oisd"}]},"parentalControl":{"services":[{"id":"tiktok","active":true}]}}`},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			var body []byte
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c.Equal(r.Method, "POST")
				c.Equal(r.URL.Path, "/profiles")
				var err error
				body, err = io.ReadAll(r.Body)
				c.NoErr(err)
				_, err = w.Write([]byte(`{"data":{"id":"abc123"}}`))
				c.NoErr(err)
			}))
			defer ts.Close()
			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)

			id, err := client.Profiles.Create(t.Context(), tt.request)
			c.NoErr(err)

			c.Equal(id, "abc123")
			c.Equal(decodeJSON(t, body), decodeJSON(t, tt.want))
			c.True(reflect.DeepEqual(tt.request, tests()[i].request))
		})
	}
}

func TestProfileCreateRejectsMissingID(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"bare_null", `null`},
		{"null_data", `{"data":null}`},
		{"empty_id", `{"data":{}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(ts.Close)
			client, err := New("k", WithBaseURL(ts.URL))
			c.NoErr(err)

			id, err := client.Profiles.Create(t.Context(), &CreateProfileRequest{Name: new("x")})
			c.Equal(id, "")
			apiErr, ok := errors.AsType[*Error](err)
			c.True(ok)
			c.Equal(apiErr.Type, ErrorTypeMalformed)
			c.True(strings.HasPrefix(err.Error(), "create profile: ")) //nolint:tricorder // errstrcmp: the operation prefix is the contract
		})
	}
}
