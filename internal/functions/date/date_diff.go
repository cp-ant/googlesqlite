package date

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func DATE_DIFF(a, b time.Time, part string) (value.Value, error) {
	if firstWeekday, ok := helper.WeekPartToOffset[part]; ok {
		return value.IntValue(helper.WeekNumber(a, firstWeekday) - helper.WeekNumber(b, firstWeekday)), nil
	}
	yearISOA, _ := a.ISOWeek()
	yearISOB, _ := b.ISOWeek()
	switch part {
	case "DAY":
		// The number of midnights between the two arguments.
		return value.IntValue(helper.DayNumber(a) - helper.DayNumber(b)), nil
	case "MONTH":
		return value.IntValue((a.Year()*12 + int(a.Month())) - (b.Year()*12 + int(b.Month()))), nil
	case "QUARTER":
		return value.IntValue((a.Year()*4 + helper.Quarter(a)) - (b.Year()*4 + helper.Quarter(b))), nil
	case "YEAR":
		return value.IntValue(a.Year() - b.Year()), nil
	case "ISOYEAR":
		return value.IntValue(yearISOA - yearISOB), nil
	}
	return nil, fmt.Errorf("unexpected part value %s", part)
}

var BindDateDiff = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
	t, err := a.ToTime()
	if err != nil {
		return nil, err
	}
	t2, err := b.ToTime()
	if err != nil {
		return nil, err
	}
	part, err := c.ToString()
	if err != nil {
		return nil, err
	}
	return DATE_DIFF(t, t2, part)
})
