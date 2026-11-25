package bit

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/value"
)

// bytesOperands returns both operands of a bitwise operator over BYTES, which
// must have the same length; ok is false when the operands are INT64.
func bytesOperands(a, b value.Value) (x, y []byte, ok bool, err error) {
	if _, isBytes := a.(value.BytesValue); !isBytes {
		return nil, nil, false, nil
	}
	if x, err = a.ToBytes(); err != nil {
		return nil, nil, true, err
	}
	if y, err = b.ToBytes(); err != nil {
		return nil, nil, true, err
	}
	if len(x) != len(y) {
		return nil, nil, true, fmt.Errorf(
			"bitwise binary operator for BYTES requires equal length of the inputs: %d and %d",
			len(x), len(y),
		)
	}
	return x, y, true, nil
}

func combine(a, b value.Value, ints func(x, y int64) int64, bytes func(x, y byte) byte) (value.Value, error) {
	x, y, ok, err := bytesOperands(a, b)
	if err != nil {
		return nil, err
	}
	if ok {
		out := make([]byte, len(x))
		for i := range x {
			out[i] = bytes(x[i], y[i])
		}
		return value.BytesValue(out), nil
	}
	va, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	vb, err := b.ToInt64()
	if err != nil {
		return nil, err
	}
	return value.IntValue(ints(va, vb)), nil
}

// shiftBytes shifts b by n bits, keeping its length and filling with zero
// bits.
func shiftBytes(b []byte, left bool, n int64) value.Value {
	out := make([]byte, len(b))
	if n >= int64(len(b))*8 {
		return value.BytesValue(out)
	}
	whole, rest := int(n/8), uint(n%8)
	for i := range out {
		if left {
			if from := i + whole; from < len(b) {
				out[i] = b[from] << rest
				if from+1 < len(b) {
					out[i] |= byte(uint16(b[from+1]) >> (8 - rest))
				}
			}
		} else if from := i - whole; from >= 0 {
			out[i] = b[from] >> rest
			if from > 0 {
				out[i] |= byte(uint16(b[from-1]) << (8 - rest))
			}
		}
	}
	return value.BytesValue(out)
}
