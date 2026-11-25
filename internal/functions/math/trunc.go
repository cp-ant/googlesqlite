package math

import (
	"math"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// TRUNC rounds towards zero.
func TRUNC(x value.Value, digits int64) (value.Value, error) {
	if v, ok := x.(value.FloatValue); ok && digits == 0 {
		return value.FloatValue(math.Trunc(float64(v))), nil
	}
	return toDigits(x, digits, value.TruncateRat)
}

var BindTrunc = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	digits, err := digitsArgument("TRUNC", args)
	if err != nil {
		return nil, err
	}
	return TRUNC(args[0], digits)
})
