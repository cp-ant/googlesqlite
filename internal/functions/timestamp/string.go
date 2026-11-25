package timestamp

import (
	"fmt"
	"strings"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func STRING(t time.Time, zone string) (value.Value, error) {
	loc, err := value.ToLocation(zone)
	if err != nil {
		return nil, err
	}
	t = t.In(loc)
	offset := strings.TrimSuffix(t.Format("-07:00"), ":00")
	return value.StringValue(t.Format("2006-01-02 15:04:05") + value.SecondFraction(t) + offset), nil
}

func BindString(args ...value.Value) (value.Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return nil, fmt.Errorf("STRING: invalid number of arguments: got %d, want 1 or 2", len(args))
	}
	if helper.ExistsNull(args) {
		return nil, nil
	}
	jsonValue, ok := args[0].(value.JsonValue)
	if ok {
		s, ok := jsonValue.Interface().(string)
		if !ok {
			return nil, fmt.Errorf("STRING: the JSON value is not a string: %s", string(jsonValue))
		}
		return value.StringValue(s), nil
	}
	switch v := args[0].(type) {
	case value.DateValue, value.DatetimeValue, value.TimeValue:
		return value.StringValue(v.Format('t')), nil
	}
	t, err := args[0].ToTime()
	if err != nil {
		return nil, err
	}
	var zone string
	if len(args) == 2 {
		z, err := args[1].ToString()
		if err != nil {
			return nil, err
		}
		zone = z
	}
	return STRING(t, zone)
}
