package math

import (
	"fmt"
	"math/big"

	"github.com/goccy/googlesqlite/internal/value"
)

func POW(x, y value.Value) (value.Value, error) {
	xf, err := x.ToFloat64()
	if err != nil {
		return nil, err
	}
	yf, err := y.ToFloat64()
	if err != nil {
		return nil, err
	}
	result := pow(xf, yf)
	if isFinite(xf) && isFinite(yf) && !isFinite(result) {
		return nil, fmt.Errorf("floating point error in function: POW(%v, %v)", xf, yf)
	}
	_, xIsNumeric := x.(*value.NumericValue)
	_, yIsNumeric := y.(*value.NumericValue)
	if xIsNumeric || yIsNumeric {
		return value.NewNumeric(new(big.Rat).SetFloat64(result), isBigNumeric(x) || isBigNumeric(y)), nil
	}
	return value.FloatValue(result), nil
}
