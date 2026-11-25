package datetime

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/date"
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func DATETIME_TRUNC(t time.Time, part string) (value.Value, error) {
	if unit, ok := helper.TimeUnits[part]; ok {
		return value.DatetimeValue(helper.TruncateTime(t, unit)), nil
	}
	date, err := date.DATE_TRUNC(t, part)
	if err != nil {
		return nil, fmt.Errorf("DATETIME_TRUNC: %w", err)
	}
	start, err := date.ToTime()
	if err != nil {
		return nil, fmt.Errorf("DATETIME_TRUNC: %w", err)
	}
	return value.DatetimeValue(start), nil
}

var BindDatetimeTrunc = helper.Scalar2(func(a, b value.Value) (value.Value, error) {
	t, err := a.ToTime()
	if err != nil {
		return nil, err
	}
	part, err := b.ToString()
	if err != nil {
		return nil, err
	}
	return DATETIME_TRUNC(t, part)
})
