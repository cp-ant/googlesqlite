package hll

import (
	"github.com/goccy/googlesqlite/internal/value"
)

// merger joins serialized sketches.
type merger struct {
	sketch *Sketch
}

func (m *merger) Step(sketch []byte) error {
	s, err := ParseSketch(sketch)
	if err != nil {
		return err
	}
	if m.sketch == nil {
		m.sketch = s
		return nil
	}
	return m.sketch.Merge(s)
}

type HLL_COUNT_MERGE struct {
	merger
}

func (f *HLL_COUNT_MERGE) Done() (value.Value, error) {
	if f.sketch == nil {
		return value.IntValue(0), nil
	}
	return value.IntValue(f.sketch.Estimate()), nil
}
