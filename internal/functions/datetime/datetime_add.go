package datetime

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/date"
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func DATETIME_ADD(t time.Time, v int64, part string) (value.Value, error) {
	switch part {
	case "MICROSECOND":
		return addDuration(t, v, time.Microsecond)
	case "MILLISECOND":
		return addDuration(t, v, time.Millisecond)
	case "SECOND":
		return addDuration(t, v, time.Second)
	case "MINUTE":
		return addDuration(t, v, time.Minute)
	case "HOUR":
		return addDuration(t, v, time.Hour)
	default:
		date, err := date.DATE_ADD(t, v, part)
		if err != nil {
			return nil, fmt.Errorf("DATETIME_ADD: %w", err)
		}
		datetime, err := date.ToTime()
		if err != nil {
			return nil, fmt.Errorf("DATETIME_ADD: %w", err)
		}
		return value.DatetimeValue(
			time.Date(
				datetime.Year(),
				datetime.Month(),
				datetime.Day(),
				t.Hour(),
				t.Minute(),
				t.Second(),
				t.Nanosecond(),
				t.Location(),
			),
		), nil
	}
}

func addDuration(t time.Time, v int64, unit time.Duration) (value.Value, error) {
	sum, err := helper.AddDuration(t, v, unit)
	if err != nil {
		return nil, err
	}
	return value.DatetimeValue(sum), nil
}

var BindDatetimeAdd = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
	t, err := a.ToTime()
	if err != nil {
		return nil, err
	}
	num, err := b.ToInt64()
	if err != nil {
		return nil, err
	}
	part, err := c.ToString()
	if err != nil {
		return nil, err
	}
	return DATETIME_ADD(t, num, part)
})
