package stat_aggregate

import (
	"math"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type STDDEV_SAMP struct {
	moments
}

func (f *STDDEV_SAMP) Step(v value.Value, opt *helper.Option) error {
	return f.addValues(v, v)
}

func (f *STDDEV_SAMP) Done() (value.Value, error) {
	variance, ok := f.sample(f.varianceX).(value.FloatValue)
	if !ok {
		return nil, nil
	}
	return value.FloatValue(math.Sqrt(float64(variance))), nil
}
