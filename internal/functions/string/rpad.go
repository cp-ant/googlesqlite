package string

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// RPAD pads originalValue on the right to returnLength characters or bytes.
func RPAD(originalValue value.Value, returnLength int64, pattern value.Value) (value.Value, error) {
	return pad("RPAD", originalValue, returnLength, pattern, false)
}

var BindRpad = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	length, err := args[1].ToInt64()
	if err != nil {
		return nil, err
	}
	var pat value.Value
	if len(args) > 2 {
		pat = args[2]
	}
	return RPAD(args[0], length, pat)
})
