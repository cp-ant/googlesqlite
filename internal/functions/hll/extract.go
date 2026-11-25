package hll

import (
	"github.com/goccy/googlesqlite/internal/value"
)

// HLL_COUNT_EXTRACT is registered as a scalar function (not an
// aggregate) — it accepts a serialized sketch and returns its
// cardinality.
func HLL_COUNT_EXTRACT(sketch []byte) (value.Value, error) {
	s, err := ParseSketch(sketch)
	if err != nil {
		return nil, err
	}
	return value.IntValue(s.Estimate()), nil
}
