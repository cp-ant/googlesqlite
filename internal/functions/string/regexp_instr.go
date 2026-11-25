package string

import (
	"fmt"
	"unicode/utf8"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func REGEXP_INSTR(sourceValue, exprValue value.Value, position, occurrence, occurrencePos int64) (value.Value, error) {
	if position <= 0 {
		return nil, fmt.Errorf("REGEXP_INSTR: unexpected position number. position must be positive number")
	}
	if occurrence <= 0 {
		return nil, fmt.Errorf("REGEXP_INSTR: unexpected occurrence number. occurrence must be positive number")
	}
	if occurrencePos != 0 && occurrencePos != 1 {
		return nil, fmt.Errorf("REGEXP_INSTR: unexpected occurrence position. it must be 0 or 1")
	}
	occ, err := helper.SafeInt(occurrence)
	if err != nil {
		return nil, err
	}
	operand, re, err := regexpOperands(sourceValue, exprValue)
	if err != nil {
		return nil, err
	}
	text, ok := operand.from(position)
	if !ok || re.String() == "" {
		return value.IntValue(0), nil
	}
	matches := re.FindAllStringSubmatchIndex(text, occ)
	if len(matches) < occ {
		return value.IntValue(0), nil
	}
	match := matches[occ-1]
	start := match[len(match)-2+int(occurrencePos)]
	if start < 0 {
		return value.IntValue(0), nil
	}
	return value.IntValue(position + int64(utf8.RuneCountInString(text[:start]))), nil
}

var BindRegexpInstr = helper.ScalarN(func(args ...value.Value) (value.Value, error) {
	var (
		pos           int64 = 1
		occurrence    int64 = 1
		occurrencePos int64 = 0
	)
	if len(args) > 2 {
		p, err := args[2].ToInt64()
		if err != nil {
			return nil, err
		}
		pos = p
	}
	if len(args) > 3 {
		o, err := args[3].ToInt64()
		if err != nil {
			return nil, err
		}
		occurrence = o
	}
	if len(args) > 4 {
		p, err := args[4].ToInt64()
		if err != nil {
			return nil, err
		}
		occurrencePos = p
	}
	return REGEXP_INSTR(args[0], args[1], pos, occurrence, occurrencePos)
})
