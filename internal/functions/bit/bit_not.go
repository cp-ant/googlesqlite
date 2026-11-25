package bit

import "github.com/goccy/googlesqlite/internal/value"

// BIT_NOT returns the bitwise complement of an INT64 or BYTES value.
func BIT_NOT(a value.Value) (value.Value, error) {
	if x, ok := a.(value.BytesValue); ok {
		out := make([]byte, len(x))
		for i := range x {
			out[i] = ^x[i]
		}
		return value.BytesValue(out), nil
	}
	v, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	return value.IntValue(^v), nil
}
