package internal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	googlesql "github.com/goccy/go-googlesql"

	"github.com/goccy/googlesqlite/internal/value"
)

// javaScriptArgument converts a SQL argument to the plain Go shape that
// encodes as its JavaScript counterpart: a STRUCT becomes an object, an
// ARRAY an array and BYTES a base64 string.
func javaScriptArgument(v value.Value) any {
	switch v := v.(type) {
	case nil:
		return nil
	case *value.StructValue:
		fields := make(map[string]any, len(v.Keys))
		for i, key := range v.Keys {
			fields[key] = javaScriptArgument(v.Values[i])
		}
		return fields
	case *value.ArrayValue:
		elems := make([]any, 0, len(v.Values))
		for _, elem := range v.Values {
			elems = append(elems, javaScriptArgument(elem))
		}
		return elems
	case value.BytesValue:
		return base64.StdEncoding.EncodeToString([]byte(v))
	}
	return v.Interface()
}

// valueFromJavaScript converts an exported JavaScript result (nil, bool,
// string, a Go number, []any or map[string]any) to a value of the declared
// SQL type. Object properties fill STRUCT fields by name.
func valueFromJavaScript(t googlesql.Googlesql_TypeNode, v any) (value.Value, error) {
	if v == nil {
		return nil, nil
	}
	switch kind := m1(t.Kind()); kind {
	case googlesql.TypeKindTypeInt32, googlesql.TypeKindTypeInt64, googlesql.TypeKindTypeUint32, googlesql.TypeKindTypeUint64:
		return value.IntValue(jsToInt64(v)), nil
	case googlesql.TypeKindTypeBool:
		return value.BoolValue(jsToBool(v)), nil
	case googlesql.TypeKindTypeFloat, googlesql.TypeKindTypeDouble:
		return value.FloatValue(jsToFloat64(v)), nil
	case googlesql.TypeKindTypeString, googlesql.TypeKindTypeEnum:
		return value.StringValue(jsToString(v)), nil
	case googlesql.TypeKindTypeBytes:
		return value.BytesValue(jsToString(v)), nil
	case googlesql.TypeKindTypeDate:
		d, err := value.ParseDate(jsToString(v))
		if err != nil {
			return nil, err
		}
		return value.DateValue(d), nil
	case googlesql.TypeKindTypeDatetime:
		d, err := value.ParseDatetime(jsToString(v))
		if err != nil {
			return nil, err
		}
		return value.DatetimeValue(d), nil
	case googlesql.TypeKindTypeTime:
		d, err := value.ParseTime(jsToString(v))
		if err != nil {
			return nil, err
		}
		return value.TimeValue(d), nil
	case googlesql.TypeKindTypeTimestamp:
		d, err := value.ParseTimestamp(jsToString(v), time.UTC)
		if err != nil {
			return nil, err
		}
		return value.TimestampValue(d), nil
	case googlesql.TypeKindTypeInterval:
		return value.ParseInterval(jsToString(v))
	case googlesql.TypeKindTypeNumeric, googlesql.TypeKindTypeBignumeric:
		return value.NewNumeric(jsToRat(v), kind == googlesql.TypeKindTypeBignumeric), nil
	case googlesql.TypeKindTypeJson:
		text, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return value.JsonValue(text), nil
	case googlesql.TypeKindTypeArray:
		elems, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("expected a JavaScript array, got %T", v)
		}
		elemType := m1(m1(t.AsArray()).ElementType())
		ret := &value.ArrayValue{}
		for _, elem := range elems {
			converted, err := valueFromJavaScript(elemType, elem)
			if err != nil {
				return nil, err
			}
			ret.Values = append(ret.Values, converted)
		}
		return ret, nil
	case googlesql.TypeKindTypeStruct:
		props, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("expected a JavaScript object, got %T", v)
		}
		fields, err := m1(t.AsStruct()).Fields()
		if err != nil {
			return nil, err
		}
		ret := &value.StructValue{M: map[string]value.Value{}}
		for _, field := range fields {
			converted, err := valueFromJavaScript(field.Type_, props[field.Name])
			if err != nil {
				return nil, err
			}
			ret.Keys = append(ret.Keys, field.Name)
			ret.Values = append(ret.Values, converted)
			ret.M[field.Name] = converted
		}
		return ret, nil
	case googlesql.TypeKindTypeGeography:
		base, err := ValueFromGoValue(v)
		if err != nil {
			return nil, err
		}
		return CastValue(t, base)
	default:
		return nil, fmt.Errorf("unsupported cast %v from JavaScript value", kind)
	}
}

func jsToInt64(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	case *big.Int:
		return x.Int64()
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	}
	return 0
}

func jsToFloat64(v any) float64 {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float64:
		return x
	case bool:
		if x {
			return 1
		}
		return 0
	case *big.Int:
		f := new(big.Float).SetInt(x)
		r, _ := f.Float64()
		return r
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}

func jsToBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	}
	return v != nil
}

func jsToString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return jsFormatNumber(x)
	case bool:
		return strconv.FormatBool(x)
	case *big.Int:
		return x.String()
	}
	return fmt.Sprint(v)
}

func jsToRat(v any) *big.Rat {
	r := new(big.Rat)
	switch x := v.(type) {
	case int:
		r.SetInt64(int64(x))
	case int64:
		r.SetInt64(x)
	case float64:
		r.SetFloat64(x)
	case *big.Int:
		r.SetInt(x)
	case string:
		r.SetString(x)
	}
	return r
}

// jsFormatNumber writes a number the way JavaScript's Number::toString does.
func jsFormatNumber(x float64) string {
	abs := math.Abs(x)
	switch {
	case math.IsNaN(x):
		return "NaN"
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	case x == 0:
		return "0"
	case abs >= 1e-6 && abs < 1e21:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(x, 'e', -1, 64), "e")
	return mantissa + "e" + exponent[:1] + strings.TrimLeft(exponent[1:], "0")
}
