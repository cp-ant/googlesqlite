package math

import (
	"errors"

	"github.com/goccy/googlesqlite/internal/value"
)

// safely returns NULL for a result that is out of range.
func safely(v value.Value, err error) (value.Value, error) {
	if errors.Is(err, value.ErrOutOfRange) {
		return nil, nil
	}
	return v, err
}

func SAFE_ADD(x, y value.Value) (value.Value, error) {
	return safely(x.Add(y))
}
