package json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func PARSE_JSON(expr, mode string) (value.Value, error) {
	v, err := decodeJSON(expr)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeCanonicalJSON(&buf, v, mode == "round"); err != nil {
		return nil, err
	}
	return value.JsonValue(buf.String()), nil
}

// decodeJSON reads the text of a JSON value and keeps its numbers as they are.
// Of two members of an object with the same key the first one stays.
func decodeJSON(text string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	v, err := decodeJSONValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("PARSE_JSON: unexpected trailing content")
	}
	return v, nil
}

func decodeJSONValue(dec *json.Decoder) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		object := map[string]any{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			member, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			if _, ok := object[key.(string)]; !ok {
				object[key.(string)] = member
			}
		}
		_, err := dec.Token()
		return object, err
	case json.Delim('['):
		array := []any{}
		for dec.More() {
			element, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			array = append(array, element)
		}
		_, err := dec.Token()
		return array, err
	}
	return token, nil
}

func encodeJSON(v any) (value.Value, error) {
	var buf bytes.Buffer
	if err := writeCanonicalJSON(&buf, v, true); err != nil {
		return nil, err
	}
	return value.JsonValue(buf.String()), nil
}

func writeCanonicalJSON(buf *bytes.Buffer, v any, round bool) error {
	switch vv := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(vv))
		for k := range vv {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			buf.Write(value.AppendJSONString(nil, k))
			buf.WriteByte(':')
			if err := writeCanonicalJSON(buf, vv[k], round); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	case []any:
		buf.WriteByte('[')
		for i, e := range vv {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonicalJSON(buf, e, round); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case json.Number:
		s, err := canonicalJSONNumber(string(vv), round)
		if err != nil {
			return err
		}
		buf.WriteString(s)
	case string:
		buf.Write(value.AppendJSONString(nil, vv))
	case bool:
		buf.WriteString(strconv.FormatBool(vv))
	case nil:
		buf.WriteString("null")
	default:
		return fmt.Errorf("PARSE_JSON: unexpected value %T", v)
	}
	return nil
}

func canonicalJSONNumber(s string, round bool) (string, error) {
	if !strings.ContainsAny(s, ".eE") {
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return strconv.FormatInt(i, 10), nil
		}
		if u, err := strconv.ParseUint(s, 10, 64); err == nil {
			return strconv.FormatUint(u, 10), nil
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(f, 0) {
		return "", fmt.Errorf("PARSE_JSON: number overflow parsing '%s'", s)
	}
	out := value.FormatJSONFloat(f)
	if !round {
		in, ok := new(big.Rat).SetString(s)
		back, _ := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', -1, 64))
		if !ok || in.Cmp(back) != 0 {
			return "", fmt.Errorf("PARSE_JSON: input number: %s cannot round-trip through string representation", s)
		}
	}
	return out, nil
}

var BindParseJson = helper.Scalar2(func(a, b value.Value) (value.Value, error) {
	v, err := a.ToString()
	if err != nil {
		return nil, err
	}
	mode, err := b.ToString()
	if err != nil {
		return nil, err
	}
	switch mode {
	case "exact", "round":
	default:
		return nil, fmt.Errorf("PARSE_JSON: unexpected wide_number_mode: %s", mode)
	}
	return PARSE_JSON(v, mode)
})
