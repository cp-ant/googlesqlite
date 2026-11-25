package time

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func TIME_SUB(t time.Time, v int64, part string) (value.Value, error) {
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
	}
	return nil, fmt.Errorf("TIME_SUB: unexpected part value %s", part)
}

var BindTimeSub = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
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
	return TIME_SUB(t, num, part)
})
