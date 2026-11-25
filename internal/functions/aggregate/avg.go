package aggregate

import (
	"math/big"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type AVG struct {
	mean    float64
	numeric *value.NumericValue
	num     int64
}

func (f *AVG) Step(v value.Value, opt *helper.Option) error {
	if v == nil {
		return nil
	}
	f.num++
	if n, ok := v.(*value.NumericValue); ok {
		if f.numeric == nil {
			f.numeric = n
			return nil
		}
		// The sum can be out of the range of the type.
		f.numeric = &value.NumericValue{Rat: new(big.Rat).Add(f.numeric.Rat, n.Rat), IsBigNumeric: n.IsBigNumeric}
		return nil
	}
	number, err := v.ToFloat64()
	if err != nil {
		return err
	}
	// BigQuery keeps the mean, not the sum, and multiplies by the weight of
	// the new value. The last digit depends on both.
	f.mean += (number - f.mean) * (1 / float64(f.num))
	return nil
}

func (f *AVG) Done() (value.Value, error) {
	if f.num == 0 {
		return nil, nil
	}
	if n := f.numeric; n != nil {
		return value.NewNumeric(new(big.Rat).Quo(n.Rat, big.NewRat(f.num, 1)), n.IsBigNumeric), nil
	}
	return value.FloatValue(f.mean), nil
}
