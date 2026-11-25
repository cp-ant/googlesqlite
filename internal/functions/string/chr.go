package string

import (
	"fmt"
	"unicode/utf8"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func CHR(v int64) (value.Value, error) {
	r, err := codePoint(v)
	if err != nil {
		return nil, err
	}
	return value.StringValue(string(r)), nil
}

func codePoint(v int64) (rune, error) {
	if v < 0 || v > utf8.MaxRune || !utf8.ValidRune(rune(v)) {
		return 0, fmt.Errorf("invalid codepoint %d", v)
	}
	return rune(v), nil
}

var BindChr = helper.Scalar1(func(a value.Value) (value.Value, error) {
	v, err := a.ToInt64()
	if err != nil {
		return nil, err
	}
	return CHR(v)
})
