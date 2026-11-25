package value

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	dateText     = regexp.MustCompile(`^(\d{1,4})-(\d{1,2})-(\d{1,2})$`)
	timeText     = regexp.MustCompile(`^(\d{1,2}):(\d{1,2}):(\d{1,2})(\.\d{0,6})?$`)
	datetimeText = regexp.MustCompile(`^(\S+?)[Tt ](\S+)$`)
	// A time zone follows as an offset or as a name.
	zoneText = regexp.MustCompile(`^(.*?)(?:([zZ])|([+-])(\d{1,2})(?::?(\d{2}))?| ([A-Za-z][A-Za-z0-9_/+-]*))$`)
)

func ParseDateText(s string) (time.Time, error) {
	m := dateText.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, fmt.Errorf("invalid date: %q", s)
	}
	year, month, day := atoi(m[1]), atoi(m[2]), atoi(m[3])
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if year < 1 || t.Month() != time.Month(month) || t.Day() != day {
		return time.Time{}, fmt.Errorf("invalid date: %q", s)
	}
	return t, nil
}

func ParseTimeText(s string) (time.Duration, error) {
	m := timeText.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid time: %q", s)
	}
	hour, minute, second := atoi(m[1]), atoi(m[2]), atoi(m[3])
	if hour > 23 || minute > 59 || second > 60 {
		return 0, fmt.Errorf("invalid time: %q", s)
	}
	micros := 0
	if fraction := strings.TrimPrefix(m[4], "."); fraction != "" {
		micros = atoi((fraction + "000000")[:6])
	}
	return time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute +
		time.Duration(second)*time.Second + time.Duration(micros)*time.Microsecond, nil
}

func ParseDatetimeText(s string) (time.Time, error) {
	datePart, timePart := s, ""
	if m := datetimeText.FindStringSubmatch(s); m != nil {
		datePart, timePart = m[1], m[2]
	}
	t, err := ParseDateText(datePart)
	if err != nil || timePart == "" {
		return t, err
	}
	clock, err := ParseTimeText(timePart)
	return t.Add(clock), err
}

// ParseTimestampText reads a time, which without a time zone is one in a
// location.
func ParseTimestampText(s string, location *time.Location) (time.Time, error) {
	if t, err := ParseDatetimeText(s); err == nil {
		return CivilTimeIn(t, location).UTC(), nil
	}
	m := zoneText.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, fmt.Errorf("invalid timestamp: %q", s)
	}
	t, err := ParseDatetimeText(strings.TrimRight(m[1], " "))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp: %q", s)
	}
	switch {
	case m[2] != "":
		return t, nil
	case m[3] != "":
		hour, minute := atoi(m[4]), atoi(m[5])
		if hour > 14 || minute > 59 {
			return time.Time{}, fmt.Errorf("invalid timestamp: %q", s)
		}
		offset := time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute
		if m[3] == "-" {
			offset = -offset
		}
		return t.Add(-offset), nil
	}
	zone, err := toLocation(m[6])
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp: %q", s)
	}
	return CivilTimeIn(t, zone).UTC(), nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// CivilTimeIn returns the time that a clock in a location shows a civil time.
// A clock that is set back shows some times twice, and the first one counts.
// One that is set forward leaves some out, which count from before the change.
func CivilTimeIn(civil time.Time, location *time.Location) time.Time {
	asUTC := time.Date(civil.Year(), civil.Month(), civil.Day(), civil.Hour(), civil.Minute(), civil.Second(), civil.Nanosecond(), time.UTC)
	offsetAt := func(t time.Time) time.Duration {
		_, seconds := t.In(location).Zone()
		return time.Duration(seconds) * time.Second
	}
	before, after := offsetAt(asUTC.Add(-24*time.Hour)), offsetAt(asUTC.Add(24*time.Hour))
	result := asUTC.Add(-before)
	if offsetAt(result) != before && offsetAt(asUTC.Add(-after)) == after {
		result = asUTC.Add(-after)
	}
	return result.In(location)
}
