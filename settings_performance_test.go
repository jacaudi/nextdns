package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestSettingsPerformance(t *testing.T) {
	c := is.New(t)
	client, got := recordServer(t, `{"data":{"ecs":true,"cacheBoost":false,"cnameFlattening":true}}`)

	perf, err := client.SettingsPerformance.Get(t.Context(), &GetSettingsPerformanceRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.True(reflect.DeepEqual(perf, &SettingsPerformance{ECS: new(true), CacheBoost: new(false), CNAMEFlattening: new(true)}))

	update := func() *SettingsPerformance { return &SettingsPerformance{CNAMEFlattening: new(false)} }
	u := update()
	err = client.SettingsPerformance.Update(t.Context(), &UpdateSettingsPerformanceRequest{ProfileID: "abc123", SettingsPerformance: u})
	c.NoErr(err)
	c.Equal(got.method, "PATCH")
	c.Equal(got.path, "/profiles/abc123/settings/performance")
	c.Equal(decodeJSON(t, got.body), decodeJSON(t, `{"cnameFlattening":false}`))
	c.True(reflect.DeepEqual(u, update()))
}
