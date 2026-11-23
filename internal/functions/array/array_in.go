package array

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func ARRAY_IN(a, b value.Value) (value.Value, error) {
	array, err := b.ToArray()
	if err != nil {
		return nil, err
	}
	cond, err := value.EqualAny(a, array.Values)
	if err != nil {
		return nil, err
	}
	return cond.ToValue(), nil
}

// BindInArray observes NULL itself: a NULL array holds no elements, so the
// result is FALSE whatever the search value is.
func BindInArray(args ...value.Value) (value.Value, error) {
	if args[1] == nil {
		return value.BoolValue(false), nil
	}
	return ARRAY_IN(args[0], args[1])
}
