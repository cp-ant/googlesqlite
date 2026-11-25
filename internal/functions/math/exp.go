package math

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func EXP(x value.Value) (value.Value, error) {
	return floatFunction("EXP", x, exp)
}
