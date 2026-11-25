package hll

import (
	"github.com/goccy/googlesqlite/internal/value"
)

type HLL_COUNT_MERGE_PARTIAL struct {
	merger
}

func (f *HLL_COUNT_MERGE_PARTIAL) Done() (value.Value, error) {
	if f.sketch == nil {
		return nil, nil
	}
	return value.BytesValue(f.sketch.Bytes()), nil
}
