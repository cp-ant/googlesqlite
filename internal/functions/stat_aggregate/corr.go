package stat_aggregate

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type CORR struct {
	moments
}

func (f *CORR) Step(x, y value.Value, opt *helper.Option) error {
	return f.addValues(x, y)
}

func (f *CORR) Done() (value.Value, error) {
	if f.count < 2 {
		return nil, nil
	}
	return value.FloatValue(f.correlation()), nil
}
