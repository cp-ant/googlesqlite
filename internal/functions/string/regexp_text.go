package string

import (
	"fmt"
	"regexp"

	"github.com/goccy/googlesqlite/internal/value"
)

// regexpText is a STRING or BYTES operand of a regular expression. The bytes
// of a BYTES operand are the characters U+0000 to U+00FF, so that a position
// counts characters in both.
type regexpText struct {
	text    string
	isBytes bool
}

func newRegexpText(v value.Value) (regexpText, error) {
	switch v := v.(type) {
	case value.StringValue:
		return regexpText{text: string(v)}, nil
	case value.BytesValue:
		runes := make([]rune, len(v))
		for i, b := range v {
			runes[i] = rune(b)
		}
		return regexpText{text: string(runes), isBytes: true}, nil
	}
	return regexpText{}, fmt.Errorf("regular expression: argument type must be STRING or BYTES")
}

// result returns a text made from the operand's characters.
func (t regexpText) result(text string) value.Value {
	if !t.isBytes {
		return value.StringValue(text)
	}
	b := make([]byte, 0, len(text))
	for _, r := range text {
		b = append(b, byte(r))
	}
	return value.BytesValue(b)
}

// from returns the text from the character at a position, which counts from
// 1, and whether the position is in the text.
func (t regexpText) from(position int64) (string, bool) {
	if position == 1 {
		return t.text, true
	}
	n := int64(1)
	for i := range t.text {
		if n == position {
			return t.text[i:], true
		}
		n++
	}
	return "", false
}

// regexpOperands compiles the pattern of a function that takes a match out of
// a text, which may have one capturing group.
func regexpOperands(val, expr value.Value) (regexpText, *regexp.Regexp, error) {
	text, err := newRegexpText(val)
	if err != nil {
		return regexpText{}, nil, err
	}
	pattern, err := newRegexpText(expr)
	if err != nil {
		return regexpText{}, nil, err
	}
	re, err := compileRegexp(pattern.text)
	if err != nil {
		return regexpText{}, nil, err
	}
	if re.NumSubexp() > 1 {
		return regexpText{}, nil, fmt.Errorf("regular expressions passed into extraction functions must not have more than 1 capturing group")
	}
	return text, re, nil
}
