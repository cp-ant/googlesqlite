package string

import (
	"bytes"
	"fmt"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// padding is what LPAD and RPAD add to a value of size characters or bytes to
// make it length long: pattern repeated and cut.
func padding[T rune | byte](name string, size int, length int64, pattern []T) ([]T, error) {
	if length < 0 {
		return nil, fmt.Errorf("%s: length must be 0 or greater: %d", name, length)
	}
	if len(pattern) == 0 {
		return nil, fmt.Errorf("%s: the pattern is empty", name)
	}
	n, err := helper.SafeInt(length)
	if err != nil {
		return nil, err
	}
	missing := max(n-size, 0)
	out := make([]T, missing)
	for i := range out {
		out[i] = pattern[i%len(pattern)]
	}
	return out, nil
}

// pad returns the first length characters or bytes of v, with the padding that
// is missing on the left or on the right.
func pad(name string, v value.Value, length int64, pattern value.Value, left bool) (value.Value, error) {
	switch v.(type) {
	case value.StringValue:
		s, err := v.ToString()
		if err != nil {
			return nil, err
		}
		text, fill := []rune(s), []rune{' '}
		if pattern != nil {
			p, err := pattern.ToString()
			if err != nil {
				return nil, err
			}
			fill = []rune(p)
		}
		add, err := padding(name, len(text), length, fill)
		if err != nil {
			return nil, err
		}
		kept := string(text[:min(int64(len(text)), length)])
		if left {
			return value.StringValue(string(add) + kept), nil
		}
		return value.StringValue(kept + string(add)), nil
	case value.BytesValue:
		b, err := v.ToBytes()
		if err != nil {
			return nil, err
		}
		fill := []byte{' '}
		if pattern != nil {
			if fill, err = pattern.ToBytes(); err != nil {
				return nil, err
			}
		}
		add, err := padding(name, len(b), length, fill)
		if err != nil {
			return nil, err
		}
		kept := b[:min(int64(len(b)), length)]
		if left {
			return value.BytesValue(bytes.Join([][]byte{add, kept}, nil)), nil
		}
		return value.BytesValue(bytes.Join([][]byte{kept, add}, nil)), nil
	}
	return nil, fmt.Errorf("%s: the first argument must be STRING or BYTES", name)
}
