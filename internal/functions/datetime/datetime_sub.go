package datetime

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/date"
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func DATETIME_SUB(t time.Time, v int64, part string) (value.Value, error) {
	switch part {
	case "MICROSECOND":
		return addDuration(t, -v, time.Microsecond)
	case "MILLISECOND":
		return addDuration(t, -v, time.Millisecond)
	case "SECOND":
		return addDuration(t, -v, time.Second)
	case "MINUTE":
		return addDuration(t, -v, time.Minute)
	case "HOUR":
		return addDuration(t, -v, time.Hour)
	default:
		date, err := date.DATE_SUB(t, v, part)
		if err != nil {
			return nil, fmt.Errorf("DATETIME_SUB: %w", err)
		}
		datetime, err := date.ToTime()
		if err != nil {
			return nil, fmt.Errorf("DATETIME_SUB: %w", err)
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

var BindDatetimeSub = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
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
	return DATETIME_SUB(t, num, part)
})
