package math

import (
	"fmt"
	"math"
	"math/big"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// maxFloatDigits is more decimal places than a FLOAT64 has.
const maxFloatDigits = 1100

// toDigits rounds or truncates the exact value of a number.
func toDigits(x value.Value, digits int64, f func(*big.Rat, int) *big.Rat) (value.Value, error) {
	if n, ok := x.(*value.NumericValue); ok {
		scale := int64(9)
		if n.IsBigNumeric {
			scale = 38
		}
		if digits >= scale {
			return n, nil
		}
		if digits < -scale*10 {
			return &value.NumericValue{Rat: new(big.Rat), IsBigNumeric: n.IsBigNumeric}, nil
		}
		return &value.NumericValue{Rat: f(n.Rat, int(digits)), IsBigNumeric: n.IsBigNumeric}, nil
	}
	v, err := x.ToFloat64()
	if err != nil {
		return nil, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || digits > maxFloatDigits {
		return value.FloatValue(v), nil
	}
	if digits < -maxFloatDigits {
		return value.FloatValue(0), nil
	}
	exact := new(big.Rat).SetFloat64(v)
	rounded, _ := f(exact, int(digits)).Float64()
	if rounded == 0 && math.Signbit(v) {
		rounded = math.Copysign(0, -1)
	}
	return value.FloatValue(rounded), nil
}

func digitsArgument(name string, args []value.Value) (int64, error) {
	switch len(args) {
	case 1:
		return 0, nil
	case 2:
		return args[1].ToInt64()
	}
	return 0, fmt.Errorf("%s: invalid number of arguments: got %d, want 1 or 2", name, len(args))
}

// ROUND rounds half away from zero.
func ROUND(x value.Value, digits int64) (value.Value, error) {
	if v, ok := x.(value.FloatValue); ok && digits == 0 {
		return value.FloatValue(math.Round(float64(v))), nil
	}
	return toDigits(x, digits, value.RoundRat)
}

var BindRound = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	digits, err := digitsArgument("ROUND", args)
	if err != nil {
		return nil, err
	}
	return ROUND(args[0], digits)
})
