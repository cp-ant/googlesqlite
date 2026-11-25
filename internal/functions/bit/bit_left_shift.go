package bit

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/value"
)

// BIT_LEFT_SHIFT shifts a left by b bits.
func BIT_LEFT_SHIFT(a, b value.Value) (value.Value, error) {
	vb, err := b.ToInt64()
	if err != nil {
		return nil, err
	}
	if vb < 0 {
		return nil, fmt.Errorf("bitwise shift by a negative number of bits: %d", vb)
	}
	if x, ok := a.(value.BytesValue); ok {
		return shiftBytes(x, true, vb), nil
	}
	va, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	return value.IntValue(va << vb), nil
}
