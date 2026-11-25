package math

import (
	"math"

	"github.com/goccy/googlesqlite/internal/value"
)

func ACOSH(x value.Value) (value.Value, error) {
	return floatFunction("ACOSH", x, math.Acosh)
}
