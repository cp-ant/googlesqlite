package stat_aggregate

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type VAR_POP struct {
	moments
}

func (f *VAR_POP) Step(v value.Value, opt *helper.Option) error {
	return f.addValues(v, v)
}

func (f *VAR_POP) Done() (value.Value, error) {
	return f.population(f.varianceX), nil
}
