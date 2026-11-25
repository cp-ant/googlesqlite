package bit

import "github.com/goccy/googlesqlite/internal/value"

// BIT_OR returns the bitwise OR of two INT64 or two BYTES values.
func BIT_OR(a, b value.Value) (value.Value, error) {
	return combine(a, b,
		func(x, y int64) int64 { return x | y },
		func(x, y byte) byte { return x | y },
	)
}
