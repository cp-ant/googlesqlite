package helper

import "time"

// Shared helpers used by date / datetime / timestamp / time
// per-spec functions.

// WeekPartToOffset has the weekday that the weeks of a date part start on.
var WeekPartToOffset = map[string]int{
	"WEEK":           0,
	"WEEK_SUNDAY":    0,
	"WEEK_MONDAY":    1,
	"ISOWEEK":        1,
	"WEEK_TUESDAY":   2,
	"WEEK_WEDNESDAY": 3,
	"WEEK_THURSDAY":  4,
	"WEEK_FRIDAY":    5,
	"WEEK_SATURDAY":  6,
}

// AddMonth adds months to a time. The day is the last one of the month where
// the month is too short.
func AddMonth(t time.Time, m int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(m), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), lastDay)-1)
}

func AddYear(t time.Time, y int) time.Time {
	return AddMonth(t, 12*y)
}

func Quarter(t time.Time) int {
	return (int(t.Month())-1)/3 + 1
}

// DayNumber returns the number of days from 1970-01-01 to the date of a time.
func DayNumber(t time.Time) int64 {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / (24 * 60 * 60)
}

// WeekNumber returns the number of weeks, which start on a weekday, from the
// one of 1970-01-01 to the one of a date.
func WeekNumber(t time.Time, firstWeekday int) int64 {
	const thursday = 4 // the weekday of 1970-01-01
	days := DayNumber(t) + int64((thursday-firstWeekday+7)%7)
	if days < 0 {
		days -= 6
	}
	return days / 7
}

// WeekStart returns the first day of the week, which starts on a weekday, that
// a date is in.
func WeekStart(t time.Time, firstWeekday int) time.Time {
	return DateOf(t).AddDate(0, 0, -((int(t.Weekday()) - firstWeekday + 7) % 7))
}

// WeekOfYear returns the number of a date's week, where the first weekday of
// the year starts week 1 and the days before it are in week 0.
func WeekOfYear(t time.Time, firstWeekday time.Weekday) int {
	return (t.YearDay() + 6 - (int(t.Weekday())-int(firstWeekday)+7)%7) / 7
}

// isoWeekday returns 1 for Monday to 7 for Sunday.
func isoWeekday(t time.Time) int {
	return (int(t.Weekday())+6)%7 + 1
}

// ISOYearStart returns the Monday of the first week of an ISO year, which is
// the week that 4 January is in.
func ISOYearStart(year int) time.Time {
	return WeekStart(time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC), 1)
}

// DateOf returns the midnight that starts the day of a time, in UTC.
func DateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
