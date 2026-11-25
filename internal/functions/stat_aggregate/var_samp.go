package stat_aggregate

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type VAR_SAMP struct {
	moments
}

func (f *VAR_SAMP) Step(v value.Value, opt *helper.Option) error {
	return f.addValues(v, v)
}

func (f *VAR_SAMP) Done() (value.Value, error) {
	return f.sample(f.varianceX), nil
}
