package json

import (
	"fmt"
	"strings"

	"github.com/goccy/googlesqlite/internal/value"
)

// JSON_ARRAY builds a JSON array containing the supplied values
// (one element per argument). NULL arguments become JSON null.
func JSON_ARRAY(args ...value.Value) (value.Value, error) {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		s, err := value.JSONText(a, value.JSONEncoding{Canonical: true})
		if err != nil {
			return nil, err
		}
		parts = append(parts, s)
	}
	return value.JsonValue("[" + strings.Join(parts, ",") + "]"), nil
}

// JSON_OBJECT(key, value, ...) builds a JSON object from alternating
// key/value pairs, JSON_OBJECT(keys, values) from two arrays. Of two members
// with the same key the first one stays.
func JSON_OBJECT(args ...value.Value) (value.Value, error) {
	if len(args)%2 != 0 {
		return nil, fmt.Errorf("JSON_OBJECT: needs an even argument count, got %d", len(args))
	}
	if len(args) == 2 {
		if keys, ok := args[0].(*value.ArrayValue); ok {
			values, err := arrayArgument(args[1])
			if err != nil {
				return nil, err
			}
			if len(keys.Values) != len(values) {
				return nil, fmt.Errorf("JSON_OBJECT: got %d keys and %d values", len(keys.Values), len(values))
			}
			args = make([]value.Value, 0, 2*len(values))
			for i, key := range keys.Values {
				args = append(args, key, values[i])
			}
		}
	}
	object := &value.StructValue{}
	for i := 0; i < len(args); i += 2 {
		if args[i] == nil {
			return nil, fmt.Errorf("JSON_OBJECT: a key cannot be NULL")
		}
		key, err := args[i].ToString()
		if err != nil {
			return nil, err
		}
		object.Keys = append(object.Keys, key)
		object.Values = append(object.Values, args[i+1])
	}
	return jsonObject(object)
}

func arrayArgument(v value.Value) ([]value.Value, error) {
	if v == nil {
		return nil, nil
	}
	array, err := v.ToArray()
	if err != nil {
		return nil, err
	}
	return array.Values, nil
}

func jsonObject(object *value.StructValue) (value.Value, error) {
	text, err := value.JSONText(object, value.JSONEncoding{Canonical: true})
	if err != nil {
		return nil, err
	}
	return value.JsonValue(text), nil
}

// BindMergeObjects joins the members of several JSON objects into one. The
// formatter spreads a JSON_OBJECT with more arguments than SQLite allows over
// several calls and puts them back together with it.
func BindMergeObjects(args ...value.Value) (value.Value, error) {
	merged := &value.StructValue{}
	for _, arg := range args {
		if arg == nil {
			return nil, nil
		}
		text, err := arg.ToString()
		if err != nil {
			return nil, err
		}
		s := &scanner{doc: text}
		if s.peek() != '{' {
			return nil, fmt.Errorf("JSON_OBJECT: %s is not an object", text)
		}
		err = s.object(func(key string) (bool, error) {
			s.out = s.out[:0]
			if err := s.value(true); err != nil {
				return false, err
			}
			merged.Keys = append(merged.Keys, key)
			merged.Values = append(merged.Values, value.JsonValue(s.out))
			return false, nil
		})
		if err != nil {
			return nil, err
		}
	}
	return jsonObject(merged)
}
