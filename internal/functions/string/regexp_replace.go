package string

import (
	"github.com/goccy/googlesqlite/internal/value"
)

func REGEXP_REPLACE(val, exprValue, replacementValue value.Value) (value.Value, error) {
	text, err := newRegexpText(val)
	if err != nil {
		return nil, err
	}
	pattern, err := newRegexpText(exprValue)
	if err != nil {
		return nil, err
	}
	replacement, err := newRegexpText(replacementValue)
	if err != nil {
		return nil, err
	}
	re, err := compileRegexp(pattern.text)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeReplacement(replacement.text, re.NumSubexp())
	if err != nil {
		return nil, err
	}
	return text.result(re.ReplaceAllString(text.text, normalized)), nil
}
