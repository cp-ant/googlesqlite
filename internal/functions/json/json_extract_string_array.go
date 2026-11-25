package json

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func JSON_EXTRACT_STRING_ARRAY(v, path string) (value.Value, error) {
	return extractStringArray(v, path, true)
}

var BindJsonExtractStringArray = helper.Scalar2(func(a, b value.Value) (value.Value, error) {
	v, err := a.ToString()
	if err != nil {
		return nil, err
	}
	path, err := b.ToString()
	if err != nil {
		return nil, err
	}
	return JSON_EXTRACT_STRING_ARRAY(v, path)
})
