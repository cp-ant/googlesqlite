package stat_aggregate

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type COVAR_POP struct {
	moments
}

func (f *COVAR_POP) Step(x, y value.Value, opt *helper.Option) error {
	return f.addValues(x, y)
}

func (f *COVAR_POP) Done() (value.Value, error) {
	return f.population(f.covariance), nil
}
