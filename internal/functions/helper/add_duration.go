package helper

import (
	"fmt"
	"time"
)

// maxUnits is more seconds, and so more minutes and hours, than the range of
// TIMESTAMP holds.
const maxUnits = int64(1) << 40

// AddDuration adds v times a unit of an hour or less, which as a Duration can
// be out of range.
func AddDuration(t time.Time, v int64, unit time.Duration) (time.Time, error) {
	var seconds, nanos int64
	if unit < time.Second {
		perSecond := int64(time.Second / unit)
		seconds, nanos = v/perSecond, v%perSecond*int64(unit)
	} else {
		if v > maxUnits || v < -maxUnits {
			return time.Time{}, fmt.Errorf("the interval of %d times %s is out of range", v, unit)
		}
		seconds = v * int64(unit/time.Second)
	}
	return time.Unix(t.Unix()+seconds, int64(t.Nanosecond())+nanos).In(t.Location()), nil
}
