package helper

import "time"

// TimeUnits has the microseconds of the date parts of a fixed length.
var TimeUnits = map[string]int64{
	"MICROSECOND": 1,
	"MILLISECOND": 1000,
	"SECOND":      1000 * 1000,
	"MINUTE":      60 * 1000 * 1000,
	"HOUR":        60 * 60 * 1000 * 1000,
}

// BoundariesBetween returns how many units of a number of microseconds start
// after b and not after a.
func BoundariesBetween(a, b time.Time, unit int64) int64 {
	return floorDivide(a.UnixMicro(), unit) - floorDivide(b.UnixMicro(), unit)
}

// WholeUnitsBetween returns how many whole units are between b and a.
func WholeUnitsBetween(a, b time.Time, unit int64) int64 {
	return (a.UnixMicro() - b.UnixMicro()) / unit
}

// TruncateTime returns the start of the unit that a civil time is in.
func TruncateTime(t time.Time, unit int64) time.Time {
	return time.UnixMicro(floorDivide(t.UnixMicro(), unit) * unit).UTC()
}

func floorDivide(a, b int64) int64 {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}
