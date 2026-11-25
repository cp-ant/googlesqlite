package string

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// LPAD pads originalValue on the left to returnLength characters or bytes.
func LPAD(originalValue value.Value, returnLength int64, pattern value.Value) (value.Value, error) {
	return pad("LPAD", originalValue, returnLength, pattern, true)
}

var BindLpad = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	if len(args) != 2 && len(args) != 3 {
		return nil, fmt.Errorf("LPAD: invalid number of arguments: got %d, want 2 or 3", len(args))
	}
	var pattern value.Value
	if len(args) == 3 {
		pattern = args[2]
	}
	length, err := args[1].ToInt64()
	if err != nil {
		return nil, err
	}
	return LPAD(args[0], length, pattern)
})
