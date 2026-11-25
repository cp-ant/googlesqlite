package math

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func SAFE_MULTIPLY(x, y value.Value) (value.Value, error) {
	return safely(x.Mul(y))
}
