package date

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// The days of 0001-01-01 and 9999-12-31.
const (
	minUnixDate = -719162
	maxUnixDate = 2932896
)

func DATE_FROM_UNIX_DATE(unixdate int64) (value.Value, error) {
	if unixdate < minUnixDate || unixdate > maxUnixDate {
		return nil, fmt.Errorf("DATE_FROM_UNIX_DATE: %d is out of range", unixdate)
	}
	return value.DateValue(time.Unix(unixdate*24*60*60, 0).UTC()), nil
}

var BindDateFromUnixDate = helper.Scalar1(func(a value.Value) (value.Value, error) {
	unixdate, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	return DATE_FROM_UNIX_DATE(unixdate)
})
