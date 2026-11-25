package timestamp

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func PARSE_TIMESTAMP_WITH_TIMEZONE(format, date, zone string) (value.Value, error) {
	loc, err := value.ToLocation(zone)
	if err != nil {
		return nil, err
	}
	t, err := helper.ParseTimeFormatIn(format, date, helper.FormatTypeTimestamp, loc, value.ToLocation)
	if err != nil {
		return nil, err
	}
	return value.TimestampValue(t.UTC()), nil
}
