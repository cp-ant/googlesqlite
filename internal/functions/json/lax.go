package json

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// LAX_* are the forgiving-cast variants of JSON value-extraction
// functions: rather than raising on type mismatch, they return NULL.
// Per the BigQuery doc, LAX_* applied to a JSON `null` returns NULL,
// and applied to a value of a different concrete JSON type returns
// NULL.
//
// Each variant accepts a single JSON-typed argument. The analyzer
// admits these once `LanguageFeatureFeatureJsonLaxValueExtractionFunctions`
// is enabled (see internal/analyzer.go newAnalyzerOptions).

// jsonScalarFromValue decodes a JSON-typed Value into a primitive Go
// scalar (int64, float64, bool, string) plus a flag indicating
// whether the JSON was a primitive at all. Objects, arrays, and the
// JSON literal `null` return ok=false.
func jsonScalarFromValue(v value.Value) (any, bool) {
	jv, ok := v.(value.JsonValue)
	if !ok {
		return nil, false
	}
	body := string(jv)
	if body == "null" || body == "" {
		return nil, false
	}
	raw, err := decodeJSON(body)
	if err != nil {
		return nil, false
	}
	return raw, raw != nil
}

// roundToInt64 rounds half away from zero, as a cast to INT64 does.
func roundToInt64(f float64) (value.Value, bool) {
	f = math.Round(f)
	if !(f >= -(1<<63) && f < 1<<63) {
		return nil, false
	}
	return value.IntValue(int64(f)), true
}

func laxInt64(raw any) (value.Value, bool) {
	text := ""
	switch v := raw.(type) {
	case bool:
		if v {
			return value.IntValue(1), true
		}
		return value.IntValue(0), true
	case json.Number:
		text = string(v)
	case string:
		text = v
	default:
		return nil, false
	}
	if i, err := strconv.ParseInt(text, 10, 64); err == nil {
		return value.IntValue(i), true
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, false
	}
	return roundToInt64(f)
}

func laxFloat64(raw any) (value.Value, bool) {
	text := ""
	switch v := raw.(type) {
	case json.Number:
		text = string(v)
	case string:
		text = v
	default:
		return nil, false
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, false
	}
	return value.FloatValue(f), true
}

func laxBool(raw any) (value.Value, bool) {
	switch v := raw.(type) {
	case bool:
		return value.BoolValue(v), true
	case json.Number:
		if f, err := v.Float64(); err == nil {
			return value.BoolValue(f != 0), true
		}
	case string:
		switch strings.ToLower(v) {
		case "true":
			return value.BoolValue(true), true
		case "false":
			return value.BoolValue(false), true
		}
	}
	return nil, false
}

func laxString(raw any) (value.Value, bool) {
	switch v := raw.(type) {
	case string:
		return value.StringValue(v), true
	case bool:
		return value.StringValue(strconv.FormatBool(v)), true
	case json.Number:
		if _, err := strconv.ParseInt(string(v), 10, 64); err == nil {
			return value.StringValue(string(v)), true
		}
		f, err := v.Float64()
		if err != nil {
			return nil, false
		}
		s, err := value.FloatValue(f).ToString()
		return value.StringValue(s), err == nil
	}
	return nil, false
}

// BindInt64 and BindBool read a JSON value of the matching type and pass other
// values through.
var BindInt64 = helper.Scalar1(func(v value.Value) (value.Value, error) {
	if _, ok := v.(value.JsonValue); !ok {
		return v, nil
	}
	raw, _ := jsonScalarFromValue(v)
	number, ok := raw.(json.Number)
	if !ok {
		return nil, fmt.Errorf("the provided JSON input is not an integer")
	}
	if i, err := strconv.ParseInt(string(number), 10, 64); err == nil {
		return value.IntValue(i), nil
	}
	f, err := number.Float64()
	if err != nil || f != math.Trunc(f) || !(f >= -(1<<63) && f < 1<<63) {
		return nil, fmt.Errorf("the provided JSON number: %s cannot be converted to an int64", number)
	}
	return value.IntValue(int64(f)), nil
})

var BindBool = helper.Scalar1(func(v value.Value) (value.Value, error) {
	if _, ok := v.(value.JsonValue); !ok {
		return v, nil
	}
	raw, _ := jsonScalarFromValue(v)
	b, ok := raw.(bool)
	if !ok {
		return nil, fmt.Errorf("the provided JSON input is not a boolean")
	}
	return value.BoolValue(b), nil
})

func bindLax(args []value.Value, conv func(any) (value.Value, bool)) (value.Value, error) {
	if helper.ExistsNull(args) {
		return nil, nil
	}
	if len(args) != 1 {
		return nil, nil
	}
	raw, ok := jsonScalarFromValue(args[0])
	if !ok {
		return nil, nil
	}
	out, ok := conv(raw)
	if !ok {
		return nil, nil
	}
	return out, nil
}

func BindLaxInt64(args ...value.Value) (value.Value, error) {
	return bindLax(args, laxInt64)
}

func BindLaxFloat64(args ...value.Value) (value.Value, error) {
	return bindLax(args, laxFloat64)
}

func BindLaxBool(args ...value.Value) (value.Value, error) {
	return bindLax(args, laxBool)
}

func BindLaxString(args ...value.Value) (value.Value, error) {
	return bindLax(args, laxString)
}
