package math

import (
	"fmt"
	"math"
	"math/big"

	"github.com/goccy/googlesqlite/internal/value"
)

func ABS(a value.Value) (value.Value, error) {
	switch a := a.(type) {
	case value.IntValue:
		if a == math.MinInt64 {
			return nil, fmt.Errorf("ABS: integer overflow")
		}
		return max(a, -a), nil
	case *value.NumericValue:
		return &value.NumericValue{Rat: new(big.Rat).Abs(a.Rat), IsBigNumeric: a.IsBigNumeric}, nil
	}
	f64, err := a.ToFloat64()
	if err != nil {
		return nil, err
	}
	return value.FloatValue(math.Abs(f64)), nil
}
