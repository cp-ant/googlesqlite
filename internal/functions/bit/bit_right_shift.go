package bit

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/value"
)

// BIT_RIGHT_SHIFT shifts a right by b bits, and zeros in.
func BIT_RIGHT_SHIFT(a, b value.Value) (value.Value, error) {
	vb, err := b.ToInt64()
	if err != nil {
		return nil, err
	}
	if vb < 0 {
		return nil, fmt.Errorf("bitwise shift by a negative number of bits: %d", vb)
	}
	if x, ok := a.(value.BytesValue); ok {
		return shiftBytes(x, false, vb), nil
	}
	va, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	return value.IntValue(uint64(va) >> vb), nil
}
