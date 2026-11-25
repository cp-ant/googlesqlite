package helper

import "github.com/goccy/googlesqlite/internal/value"

// Delimiter returns the text that an aggregation puts between two STRING or
// BYTES values. A NULL delimiter is an empty one.
func Delimiter(v value.Value) (string, error) {
	switch v := v.(type) {
	case nil:
		return "", nil
	case value.BytesValue:
		return string(v), nil
	}
	return v.ToString()
}
