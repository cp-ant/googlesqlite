package string

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func REGEXP_EXTRACT_ALL(val, expr value.Value) (value.Value, error) {
	operand, re, err := regexpOperands(val, expr)
	if err != nil {
		return nil, err
	}
	ret := &value.ArrayValue{}
	for _, match := range re.FindAllStringSubmatchIndex(operand.text, -1) {
		// BigQuery does not look for a match after the last character.
		if match[0] == len(operand.text) && operand.text != "" {
			break
		}
		start, end := match[len(match)-2], match[len(match)-1]
		if start < 0 {
			start, end = 0, 0
		}
		ret.Values = append(ret.Values, operand.result(operand.text[start:end]))
	}
	return ret, nil
}

var BindRegexpExtractAll = helper.Scalar2(REGEXP_EXTRACT_ALL)
