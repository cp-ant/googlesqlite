package json

import (
	"fmt"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func JSON_FIELD(v, fieldName string) (value.Value, error) {
	return JSON_SUBSCRIPT(v, value.StringValue(fieldName))
}

var BindJsonField = helper.Scalar2(func(a, b value.Value) (value.Value, error) {
	jsonValue, err := a.ToString()
	if err != nil {
		return nil, err
	}
	fieldName, ok := b.(value.StringValue)
	if !ok {
		return nil, fmt.Errorf("JSON_FIELD: the field name is %T", b)
	}
	return JSON_FIELD(jsonValue, string(fieldName))
})
