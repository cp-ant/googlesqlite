package math

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func SAFE_NEGATE(x value.Value) (value.Value, error) {
	return safely(UNARY_MINUS(x))
}
