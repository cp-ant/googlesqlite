package window

import (
	"math/big"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// numericWindow sums NUMERIC or BIGNUMERIC values, which SQLite's own SUM and
// AVG cannot read, over a sliding frame.
type numericWindow struct {
	sum   big.Rat
	isBig bool
	count int64
	avg   bool
}

func NewSumNumericWindowNative() func() any {
	return func() any { return &numericWindow{} }
}

func NewAvgNumericWindowNative() func() any {
	return func() any { return &numericWindow{avg: true} }
}

func (w *numericWindow) argument(stepArgs []any) (*value.NumericValue, error) {
	values, err := value.ConvertArgs(stepArgs...)
	if err != nil {
		return nil, err
	}
	values, _ = helper.ParseOptions(values...)
	values, _ = parseWindowOptions(values...)
	if len(values) == 0 || values[0] == nil {
		return nil, nil
	}
	if n, ok := values[0].(*value.NumericValue); ok {
		return n, nil
	}
	r, err := values[0].ToRat()
	if err != nil {
		return nil, err
	}
	return &value.NumericValue{Rat: r}, nil
}

func (w *numericWindow) Step(stepArgs ...any) error {
	n, err := w.argument(stepArgs)
	if err != nil || n == nil {
		return err
	}
	w.sum.Add(&w.sum, n.Rat)
	w.isBig = w.isBig || n.IsBigNumeric
	w.count++
	return nil
}

func (w *numericWindow) Inverse(stepArgs ...any) error {
	n, err := w.argument(stepArgs)
	if err != nil || n == nil {
		return err
	}
	w.sum.Sub(&w.sum, n.Rat)
	w.count--
	return nil
}

func (w *numericWindow) Done() (any, error) {
	if w.count == 0 {
		return nil, nil
	}
	result := &w.sum
	if w.avg {
		result = new(big.Rat).Quo(result, big.NewRat(w.count, 1))
	}
	return value.EncodeValue(value.NewNumeric(result, w.isBig))
}
