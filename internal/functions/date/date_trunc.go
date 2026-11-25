package date

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func DATE_TRUNC(t time.Time, part string) (value.Value, error) {
	start, err := truncateDate(t, part)
	if err != nil {
		return nil, err
	}
	return value.DateValue(start), nil
}

func truncateDate(t time.Time, part string) (time.Time, error) {
	if firstWeekday, ok := helper.WeekPartToOffset[part]; ok {
		return helper.WeekStart(t, firstWeekday), nil
	}
	day := helper.DateOf(t)
	switch part {
	case "DAY":
		return day, nil
	case "MONTH":
		return day.AddDate(0, 0, 1-day.Day()), nil
	case "QUARTER":
		return time.Date(day.Year(), time.Month(helper.Quarter(day)*3-2), 1, 0, 0, 0, 0, time.UTC), nil
	case "YEAR":
		return day.AddDate(0, 0, 1-day.YearDay()), nil
	case "ISOYEAR":
		year, _ := day.ISOWeek()
		return helper.ISOYearStart(year), nil
	}
	return time.Time{}, fmt.Errorf("unexpected part value %s", part)
}

var BindDateTrunc = helper.Scalar2(func(a, b value.Value) (value.Value, error) {
	t, err := a.ToTime()
	if err != nil {
		return nil, err
	}
	part, err := b.ToString()
	if err != nil {
		return nil, err
	}
	switch a.(type) {
	case value.DatetimeValue, value.TimestampValue:
		start, err := truncateDate(t, part)
		if err != nil {
			return nil, err
		}
		if _, ok := a.(value.TimestampValue); ok {
			return value.TimestampValue(start), nil
		}
		return value.DatetimeValue(start), nil
	}
	return DATE_TRUNC(t, part)
})
