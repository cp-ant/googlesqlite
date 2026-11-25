package string

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func REGEXP_EXTRACT(val, expr value.Value, position, occurrence int64) (value.Value, error) {
	if position <= 0 {
		return nil, fmt.Errorf("REGEXP_EXTRACT: unexpected position number. position must be positive number")
	}
	if occurrence <= 0 {
		return nil, fmt.Errorf("REGEXP_EXTRACT: unexpected occurrence number. occurrence must be positive number")
	}
	occ, err := helper.SafeInt(occurrence)
	if err != nil {
		return nil, err
	}
	operand, re, err := regexpOperands(val, expr)
	if err != nil {
		return nil, err
	}
	text, ok := operand.from(position)
	if !ok {
		return nil, nil
	}
	matches := re.FindAllStringSubmatchIndex(text, occ)
	if len(matches) < occ {
		return nil, nil
	}
	match := matches[occ-1]
	start, end := match[len(match)-2], match[len(match)-1]
	if start < 0 {
		return nil, nil
	}
	return operand.result(text[start:end]), nil
}

var BindRegexpExtract = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	var pos int64 = 1
	if len(args) > 2 {
		p, err := args[2].ToInt64()
		if err != nil {
			return nil, err
		}
		pos = p
	}
	var occurrence int64 = 1
	if len(args) > 3 {
		o, err := args[3].ToInt64()
		if err != nil {
			return nil, err
		}
		occurrence = o
	}
	return REGEXP_EXTRACT(args[0], args[1], pos, occurrence)
})
