package math

import (
	"math"

	"github.com/goccy/googlesqlite/internal/value"
)

func SQRT(x value.Value) (value.Value, error) {
	return floatFunction("SQRT", x, math.Sqrt)
}
