package stat_aggregate

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type COVAR_SAMP struct {
	moments
}

func (f *COVAR_SAMP) Step(x, y value.Value, opt *helper.Option) error {
	return f.addValues(x, y)
}

func (f *COVAR_SAMP) Done() (value.Value, error) {
	return f.sample(f.covariance), nil
}
