package math

import (
	"math"

	"github.com/goccy/googlesqlite/internal/value"
)

func ACOS(x value.Value) (value.Value, error) {
	return floatFunction("ACOS", x, math.Acos)
}
