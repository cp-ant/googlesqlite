package approx_aggregate

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/functions/hll"
	"github.com/goccy/googlesqlite/internal/value"
)

// APPROX_COUNT_DISTINCT estimates with the sketch of HLL_COUNT.INIT, and
// counts the values of the types that such a sketch cannot hold.
type APPROX_COUNT_DISTINCT struct {
	sketch   *hll.Sketch
	valueMap map[string]struct{}
}

func (f *APPROX_COUNT_DISTINCT) Step(v value.Value, opt *helper.Option) error {
	if v == nil {
		return nil
	}
	if f.sketch == nil {
		sketch, err := hll.NewSketch(hll.DefaultPrecision)
		if err != nil {
			return err
		}
		f.sketch = sketch
		f.valueMap = map[string]struct{}{}
	}
	if f.sketch.Add(v) {
		return nil
	}
	val, err := v.ToString()
	if err != nil {
		return err
	}
	f.valueMap[val] = struct{}{}
	return nil
}

func (f *APPROX_COUNT_DISTINCT) Done() (value.Value, error) {
	if f.sketch == nil {
		return value.IntValue(0), nil
	}
	return value.IntValue(f.sketch.Estimate() + int64(len(f.valueMap))), nil
}
