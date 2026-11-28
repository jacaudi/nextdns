package nextdns

import (
	"testing"
	"time"

	"github.com/matryer/is"
)

func TestTimeAgo(t *testing.T) {
	tests := []struct {
		name string
		d    time.Duration
		want TimeRef
	}{
		{"whole_days", 7 * 24 * time.Hour, "-7d"},
		{"hours", 6 * time.Hour, "-6h"},
		{"truncated_to_hour", 90 * time.Minute, "-1h"},
		{"zero", 0, "now"},
		{"negative", -time.Hour, "now"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := is.New(t)
			c.Equal(TimeAgo(tt.d), tt.want)
		})
	}
}

func TestTimeRFC3339(t *testing.T) {
	c := is.New(t)
	got := TimeRFC3339(time.Date(2026, 11, 28, 1, 2, 3, 0, time.FixedZone("x", 3600)))
	c.Equal(got, TimeRef("2026-11-28T00:02:03Z"))
}

func TestTimeUnix(t *testing.T) {
	c := is.New(t)
	c.Equal(TimeUnix(time.Unix(1615826071, 0)), TimeRef("1615826071"))
}
