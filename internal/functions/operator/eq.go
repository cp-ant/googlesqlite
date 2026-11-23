package operator

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func EQ(a, b value.Value) (value.Value, error) {
	cond, err := value.Equal(a, b)
	if err != nil {
		return nil, err
	}
	return cond.ToValue(), nil
}
