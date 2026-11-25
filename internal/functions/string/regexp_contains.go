package string

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func REGEXP_CONTAINS(val, expr value.Value) (value.Value, error) {
	text, err := newRegexpText(val)
	if err != nil {
		return nil, err
	}
	pattern, err := newRegexpText(expr)
	if err != nil {
		return nil, err
	}
	re, err := compileRegexp(pattern.text)
	if err != nil {
		return nil, err
	}
	return value.BoolValue(re.MatchString(text.text)), nil
}

var BindRegexpContains = helper.Scalar2(REGEXP_CONTAINS)
