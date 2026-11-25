package math

import (
	"math"

	"github.com/goccy/googlesqlite/internal/value"
)

func ATANH(x value.Value) (value.Value, error) {
	return floatFunction("ATANH", x, math.Atanh)
}
