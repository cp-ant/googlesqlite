package timestamp

import (
	"fmt"
	"math"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func TIMESTAMP_SECONDS(sec int64) (value.Value, error) {
	if sec > math.MaxInt64/1000000 || sec < math.MinInt64/1000000 {
		return nil, fmt.Errorf("TIMESTAMP_SECONDS: %d is out of range", sec)
	}
	return value.TimestampValue(time.UnixMicro(sec * 1000000)), nil
}

var BindTimestampSeconds = helper.Scalar1(func(a value.Value) (value.Value, error) {
	sec, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	return TIMESTAMP_SECONDS(sec)
})
