package nextdns

import (
	"reflect"
	"testing"

	"github.com/matryer/is"
)

func TestParentalControlGetDecodesUnsetRecreation(t *testing.T) {
	c := is.New(t)
	client, _ := recordServer(t, `{"data":{"safeSearch":false,"youtubeRestrictedMode":false,"blockBypass":false,"services":[],"categories":[],"recreation":{"times":{},"timezone":null}}}`)

	got, err := client.ParentalControl.Get(t.Context(), &GetParentalControlRequest{ProfileID: "abc123"})
	c.NoErr(err)
	c.Equal(*got.SafeSearch, false)
	c.True(got.Recreation.Timezone == nil)
	c.True(got.Recreation.Times != nil)
}

func TestParentalControlUpdate(t *testing.T) {
	type testCase struct {
		name    string
		control *ParentalControl
		want    string
	}
	// tests builds fresh values each call, so a second call is the
	// caller-unchanged reference.
	tests := func() []testCase {
		return []testCase{
			{"scalar", &ParentalControl{SafeSearch: new(true)}, `{"safeSearch":true}`},
			{
				"services_strip_website",
				&ParentalControl{Services: []*ParentalControlServiceEntry{{ID: "tiktok", Active: new(true), Website: new("https://www.tiktok.com")}}},
				`{"services":[{"id":"tiktok","active":true}]}`,
			},
			{
				"recreation_timezone",
				&ParentalControl{Recreation: &ParentalControlRecreation{Timezone: new("Europe/Paris")}},
				`{"recreation":{"timezone":"Europe/Paris"}}`,
			},
			{"recreation_nil", &ParentalControl{SafeSearch: new(true)}, `{"safeSearch":true}`},
			{
				"recreation_empty_schedule_not_sent",
				&ParentalControl{SafeSearch: new(true), Recreation: &ParentalControlRecreation{Times: &ParentalControlRecreationTimes{}}},
				`{"safeSearch":true}`,
			},
			{
				"recreation_no_times_not_sent",
				&ParentalControl{SafeSearch: new(true), Recreation: &ParentalControlRecreation{}},
				`{"safeSearch":true}`,
			},
			{
				"recreation_monday",
				&ParentalControl{Recreation: &ParentalControlRecreation{Times: &ParentalControlRecreationTimes{Monday: &ParentalControlRecreationInterval{Start: new("18:00"), End: new("20:00")}}}},
				`{"recreation":{"times":{"monday":{"start":"18:00","end":"20:00"}}}}`,
			},
		}
	}
	for i, tt := range tests() {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			client, got := recordServer(t, "")

			err := client.ParentalControl.Update(t.Context(), &UpdateParentalControlRequest{ProfileID: "abc123", ParentalControl: tt.control})
			c.NoErr(err)

			c.Equal(got.method, "PATCH")
			c.Equal(got.path, "/profiles/abc123/parentalControl")
			c.Equal(decodeJSON(t, got.body), decodeJSON(t, tt.want))
			c.True(reflect.DeepEqual(tt.control, tests()[i].control))
		})
	}
}
