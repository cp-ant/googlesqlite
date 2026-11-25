package timestamp

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/date"
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func TIMESTAMP_DIFF(a, b time.Time, part string) (value.Value, error) {
	if unit, ok := helper.TimeUnits[part]; ok {
		return value.IntValue(helper.WholeUnitsBetween(a, b, unit)), nil
	}
	if part == "DAY" {
		return value.IntValue(helper.WholeUnitsBetween(a, b, 24*helper.TimeUnits["HOUR"])), nil
	}
	dateDiff, err := date.DATE_DIFF(a, b, part)
	if err != nil {
		return nil, fmt.Errorf("TIMESTAMP_DIFF: %w", err)
	}
	return dateDiff, nil
}

var BindTimestampDiff = helper.Scalar3(func(a, b, c value.Value) (value.Value, error) {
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
	return TIMESTAMP_DIFF(t, t2, part)
})
