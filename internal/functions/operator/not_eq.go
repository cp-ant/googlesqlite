package operator

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func NOT_EQ(a, b value.Value) (value.Value, error) {
	cond, err := value.Equal(a, b)
	if err != nil {
		return nil, err
	}
	switch cond {
	case value.True:
		return value.BoolValue(false), nil
	case value.False:
		return value.BoolValue(true), nil
	}
	return nil, nil
}
