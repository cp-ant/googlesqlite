package math

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func LN(x value.Value) (value.Value, error) {
	return floatFunction("LN", x, ln)
}
