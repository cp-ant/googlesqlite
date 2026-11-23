package operator

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func IN(a value.Value, values ...value.Value) (value.Value, error) {
	cond, err := value.EqualAny(a, values)
	if err != nil {
		return nil, err
	}
	return cond.ToValue(), nil
}

func BindIn(args ...value.Value) (value.Value, error) {
	return IN(args[0], args[1:]...)
}
