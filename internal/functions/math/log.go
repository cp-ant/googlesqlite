package math

import (
	"fmt"
	"math"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func LOG(x, y value.Value) (value.Value, error) {
	xf, err := x.ToFloat64()
	if err != nil {
		return nil, err
	}
	base, err := y.ToFloat64()
	if err != nil {
		return nil, err
	}
	if xf <= 0 || base <= 0 || base == 1 {
		return nil, fmt.Errorf("LOG: floating point error in function LOG(%v, %v)", xf, base)
	}
	return value.FloatValue(math.Log(xf) / math.Log(base)), nil
}

var BindLog = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	if len(args) == 1 {
		return LN(args[0])
	}
	return LOG(args[0], args[1])
})
