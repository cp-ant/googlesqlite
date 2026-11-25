package math

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func SAFE_SUBTRACT(x, y value.Value) (value.Value, error) {
	return safely(x.Sub(y))
}
