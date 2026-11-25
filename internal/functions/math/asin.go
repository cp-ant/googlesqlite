package math

import (
	"math"

	"github.com/goccy/googlesqlite/internal/value"
)

func ASIN(x value.Value) (value.Value, error) {
	return floatFunction("ASIN", x, math.Asin)
}
