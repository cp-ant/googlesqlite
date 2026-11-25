package datetime

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/date"
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func DATETIME_DIFF(a, b time.Time, part string) (value.Value, error) {
	if unit, ok := helper.TimeUnits[part]; ok {
		return value.IntValue(helper.BoundariesBetween(a, b, unit)), nil
	}
	value, err := date.DATE_DIFF(a, b, part)
	if err != nil {
		return nil, fmt.Errorf("DATETIME_DIFF: %w", err)
	}
	return value, nil
}

var BindDatetimeDiff = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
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
	return DATETIME_DIFF(t, t2, part)
})
