package operator

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// BETWEEN is start <= target AND target <= end in three-valued logic: a
// bound that fails decides the result even when the other one is NULL.
func BETWEEN(target, start, end value.Value) (value.Value, error) {
	if target == nil {
		return nil, nil
	}
	var bounds [2]value.Value
	if start != nil {
		cond, err := target.GTE(start)
		if err != nil {
			return nil, err
		}
		bounds[0] = value.BoolValue(cond)
	}
	if end != nil {
		cond, err := target.LTE(end)
		if err != nil {
			return nil, err
		}
		bounds[1] = value.BoolValue(cond)
	}
	return AND(bounds[:]...)
}

// BindBetween observes NULL itself for three-valued logic, so it must
// use the KeepNull variant.
var BindBetween = helper.Scalar3KeepNull(BETWEEN)
