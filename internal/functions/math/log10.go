package math

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func LOG10(x value.Value) (value.Value, error) {
	return floatFunction("LOG10", x, log10)
}
