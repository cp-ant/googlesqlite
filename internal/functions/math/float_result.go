package math

import (
	"fmt"
	"math"
	"math/big"

	"github.com/goccy/googlesqlite/internal/value"
)

// floatFunction applies f, whose result has the type of its argument when that
// is NUMERIC or BIGNUMERIC. A result that is not finite is an error unless the
// argument is not finite either.
func floatFunction(name string, x value.Value, f func(float64) float64) (value.Value, error) {
	v, err := x.ToFloat64()
	if err != nil {
		return nil, err
	}
	result := f(v)
	if isFinite(v) && !isFinite(result) {
		return nil, fmt.Errorf("floating point error in function: %s(%v)", name, v)
	}
	if n, ok := x.(*value.NumericValue); ok {
		return value.NewNumeric(new(big.Rat).SetFloat64(result), n.IsBigNumeric), nil
	}
	return value.FloatValue(result), nil
}

func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
