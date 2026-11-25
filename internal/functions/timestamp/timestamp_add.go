package timestamp

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func TIMESTAMP_ADD(t time.Time, v int64, part string) (value.Value, error) {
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
	case "DAY":
		n, err := helper.SafeInt(v)
		if err != nil {
			return nil, err
		}
		return value.TimestampValue(t.AddDate(0, 0, n)), nil
	}
	return nil, fmt.Errorf("TIMESTAMP_ADD: unexpected part value %s", part)
}

func addDuration(t time.Time, v int64, unit time.Duration) (value.Value, error) {
	sum, err := helper.AddDuration(t, v, unit)
	if err != nil {
		return nil, err
	}
	return value.TimestampValue(sum), nil
}

var BindTimestampAdd = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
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
	return TIMESTAMP_ADD(t, num, part)
})
