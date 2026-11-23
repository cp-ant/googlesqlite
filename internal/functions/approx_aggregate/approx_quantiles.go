package approx_aggregate

import (
	"slices"
	"sync"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type APPROX_QUANTILES struct {
	once   sync.Once
	values []value.Value
	num    int64
}

func (f *APPROX_QUANTILES) Step(v value.Value, num int64, opt *helper.Option) error {
	f.once.Do(func() {
		f.num = num
	})
	f.values = append(f.values, v)
	return nil
}

func (f *APPROX_QUANTILES) Done() (value.Value, error) {
	if len(f.values) == 0 {
		return nil, nil
	}
	var err error
	slices.SortStableFunc(f.values, func(a, b value.Value) int {
		order, cmpErr := compare(a, b)
		if cmpErr != nil {
			err = cmpErr
		}
		return order
	})
	if err != nil {
		return nil, err
	}
	// The i-th boundary of num is the value of rank ceil(length * i / num),
	// and the first one the minimum.
	length := int64(len(f.values))
	num := max(f.num, 1)
	quantiles := make([]value.Value, 0, num+1)
	for i := range num + 1 {
		rank := max((length*i+num-1)/num, 1)
		quantiles = append(quantiles, f.values[rank-1])
	}
	return &value.ArrayValue{Values: quantiles}, nil
}

// compare orders a NULL before every other value.
func compare(a, b value.Value) (int, error) {
	if a == nil || b == nil {
		switch {
		case a != nil:
			return 1, nil
		case b != nil:
			return -1, nil
		}
		return 0, nil
	}
	if less, err := a.LT(b); err != nil || less {
		return -1, err
	}
	if greater, err := a.GT(b); err != nil || greater {
		return 1, err
	}
	return 0, nil
}
