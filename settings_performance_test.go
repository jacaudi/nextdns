package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsPerformance(t *testing.T) {
	type testCase struct {
		name     string
		getBody  string               // Get rows: the body served
		want     *SettingsPerformance // Get rows: the decoded value
		update   *SettingsPerformance // Update rows: the value sent; nil for a Get row
		wantBody string               // Update rows: the body the server must see
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{
				name:    "get",
				getBody: `{"data":{"ecs":true,"cacheBoost":false,"cnameFlattening":true}}`,
				want:    &SettingsPerformance{ECS: new(true), CacheBoost: new(false), CNAMEFlattening: new(true)},
			},
			{name: "update_cname_flattening", update: &SettingsPerformance{CNAMEFlattening: new(false)}, wantBody: `{"cnameFlattening":false}`},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			client, got := recordServer(t, tt.getBody)
			if tt.update == nil {
				perf, err := client.SettingsPerformance.Get(t.Context(), &GetSettingsPerformanceRequest{ProfileID: "abc123"})
				c.NoErr(err)
				c.True(reflect.DeepEqual(perf, tt.want))
				return
			}

			err := client.SettingsPerformance.Update(t.Context(), &UpdateSettingsPerformanceRequest{ProfileID: "abc123", SettingsPerformance: tt.update})
			c.NoErr(err)
			c.Equal(got.method, "PATCH")
			c.Equal(got.path, "/profiles/abc123/settings/performance")
			c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.wantBody))
			c.True(reflect.DeepEqual(tt.update, tests()[i].update))
		})
	}
}
