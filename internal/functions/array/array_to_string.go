package array

import (
	"fmt"
	"strings"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// ARRAY_TO_STRING joins STRING or BYTES elements. Without a text for NULL
// elements it leaves them out.
func ARRAY_TO_STRING(arr *value.ArrayValue, delim string, nullText ...string) (value.Value, error) {
	var elems []string
	isBytes := false
	for _, v := range arr.Values {
		if b, ok := v.(value.BytesValue); ok {
			isBytes = true
			elems = append(elems, string(b))
			continue
		}
		if v != nil {
			elems = append(elems, v.Format('t'))
		} else if len(nullText) > 0 {
			elems = append(elems, nullText[0])
		}
	}
	joined := strings.Join(elems, delim)
	if isBytes {
		return value.BytesValue(joined), nil
	}
	return value.StringValue(joined), nil
}

func BindArrayToString(args ...value.Value) (value.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("ARRAY_TO_STRING: invalid number of arguments: got %d, want at least 2", len(args))
	}
	if helper.ExistsNull(args) {
		return nil, nil
	}
	arr, err := args[0].ToArray()
	if err != nil {
		return nil, err
	}
	texts := make([]string, 0, 2)
	for _, arg := range args[1:] {
		text, err := helper.Delimiter(arg)
		if err != nil {
			return nil, err
		}
		texts = append(texts, text)
	}
	return ARRAY_TO_STRING(arr, texts[0], texts[1:]...)
}
