package stat_aggregate

import (
	"math"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type STDDEV_POP struct {
	moments
}

func (f *STDDEV_POP) Step(v value.Value, opt *helper.Option) error {
	return f.addValues(v, v)
}

func (f *STDDEV_POP) Done() (value.Value, error) {
	return f.population(math.Sqrt(f.varianceX)), nil
}
