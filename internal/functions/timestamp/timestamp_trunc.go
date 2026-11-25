package timestamp

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/date"
	"github.com/goccy/googlesqlite/internal/functions/datetime"
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func TIMESTAMP_TRUNC(t time.Time, part, zone string) (value.Value, error) {
	loc, err := value.ToLocation(zone)
	if err != nil {
		return nil, err
	}
	t = t.In(loc)
	switch part {
	case "MICROSECOND", "MILLISECOND", "SECOND":
		return value.TimestampValue(helper.TruncateTime(t, helper.TimeUnits[part]).In(loc)), nil
	case "MINUTE":
		return value.TimestampValue(t.Add(-sinceMinute(t))), nil
	case "HOUR":
		return value.TimestampValue(t.Add(-sinceMinute(t) - time.Duration(t.Minute())*time.Minute)), nil
	}
	date, err := date.DATE_TRUNC(t, part)
	if err != nil {
		return nil, fmt.Errorf("TIMESTAMP_TRUNC: %w", err)
	}
	start, err := date.ToTime()
	if err != nil {
		return nil, fmt.Errorf("TIMESTAMP_TRUNC: %w", err)
	}
	return value.TimestampValue(value.CivilTimeIn(start, loc)), nil
}

func sinceMinute(t time.Time) time.Duration {
	return time.Duration(t.Second())*time.Second + time.Duration(t.Nanosecond())
}

func BindTimestampTrunc(args ...value.Value) (value.Value, error) {
	if len(args) != 2 && len(args) != 3 {
		return nil, fmt.Errorf("TIMESTAMP_TRUNC: invalid number of arguments: got %d, want 2 or 3", len(args))
	}
	if helper.ExistsNull(args) {
		return nil, nil
	}
	t, err := args[0].ToTime()
	if err != nil {
		return nil, err
	}
	part, err := args[1].ToString()
	if err != nil {
		return nil, err
	}
	var zone string
	if len(args) == 3 {
		z, err := args[2].ToString()
		if err != nil {
			return nil, err
		}
		zone = z
	}
	if _, ok := args[0].(value.DatetimeValue); ok {
		return datetime.DATETIME_TRUNC(t, part)
	}
	return TIMESTAMP_TRUNC(t, part, zone)
}
