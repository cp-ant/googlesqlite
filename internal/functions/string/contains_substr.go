package string

import (
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// CONTAINS_SUBSTR looks for a text whatever the case of its letters and the
// form that its characters are written in.
func CONTAINS_SUBSTR(haystack, needle string) (value.Value, error) {
	return value.BoolValue(strings.Contains(
		normalizeAndCasefold(norm.NFKC, haystack),
		normalizeAndCasefold(norm.NFKC, needle),
	)), nil
}

var BindContainsSubstr = helper.Scalar2(func(a, b value.Value) (value.Value, error) {
	hay, err := a.ToString()
	if err != nil {
		return nil, err
	}
	needle, err := b.ToString()
	if err != nil {
		return nil, err
	}
	return CONTAINS_SUBSTR(hay, needle)
})
