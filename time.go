package nextdns

import (
	"strconv"
	"time"
)

// TimeRef is a point in time as the analytics and logs endpoints accept it:
// "now", a relative offset such as "-7d" or "-6h", an ISO 8601 date, or a
// Unix timestamp. Build one with TimeNow, TimeAgo, TimeRFC3339 or TimeUnix.
type TimeRef string

// TimeNow is the current time.
const TimeNow TimeRef = "now"

// TimeAgo returns the time d before now, in whole hours, written in days when
// d is a whole number of days. A d under one hour is TimeNow.
func TimeAgo(d time.Duration) TimeRef {
	h := int64(d / time.Hour)
	switch {
	case h <= 0:
		return TimeNow
	case h%24 == 0:
		return TimeRef("-" + strconv.FormatInt(h/24, 10) + "d")
	default:
		return TimeRef("-" + strconv.FormatInt(h, 10) + "h")
	}
}

// TimeRFC3339 returns t in UTC as an RFC 3339 timestamp.
func TimeRFC3339(t time.Time) TimeRef { return TimeRef(t.UTC().Format(time.RFC3339)) }

// TimeUnix returns t as a Unix timestamp in seconds.
func TimeUnix(t time.Time) TimeRef { return TimeRef(strconv.FormatInt(t.Unix(), 10)) }
