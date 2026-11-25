package hll

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/value"
)

type HLL_COUNT_INIT struct {
	sketch *Sketch
}

func (f *HLL_COUNT_INIT) Step(input value.Value, precision int64) error {
	if input == nil {
		return nil
	}
	if f.sketch == nil {
		sketch, err := NewSketch(precision)
		if err != nil {
			return err
		}
		f.sketch = sketch
	}
	if !f.sketch.Add(input) {
		return fmt.Errorf("HLL_COUNT.INIT: unsupported type %T", input)
	}
	return nil
}

func (f *HLL_COUNT_INIT) Done() (value.Value, error) {
	if f.sketch == nil {
		return nil, nil
	}
	return value.BytesValue(f.sketch.Bytes()), nil
}
