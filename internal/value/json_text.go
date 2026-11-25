package value

import (
	"encoding/base64"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// JSONEncoding selects how JSONText writes a value.
type JSONEncoding struct {
	// Canonical gives the text of a JSON value, as TO_JSON does: object keys
	// are sorted and unique, and numbers stay numbers. Without it the text is
	// that of TO_JSON_STRING, which keeps the field order and quotes the
	// numbers that a FLOAT64 cannot hold.
	Canonical bool
	// StringifyWideNumbers quotes those numbers in canonical text too.
	StringifyWideNumbers bool
}

const maxExactInt = 1 << 53

// JSONText encodes a value as JSON. The encoding of each type is that of
// json_functions.md#json_encodings.
func JSONText(v Value, enc JSONEncoding) (string, error) {
	buf, err := enc.append(nil, v)
	return string(buf), err
}

func (enc JSONEncoding) append(buf []byte, v Value) ([]byte, error) {
	switch v := v.(type) {
	case nil:
		return append(buf, "null"...), nil
	case *SafeValue:
		return enc.append(buf, v.Value)
	case JsonValue:
		return append(buf, v...), nil
	case BoolValue:
		return strconv.AppendBool(buf, bool(v)), nil
	case IntValue:
		wide := v > maxExactInt || v < -maxExactInt
		return enc.appendNumber(buf, strconv.FormatInt(int64(v), 10), wide), nil
	case FloatValue:
		return enc.appendFloat(buf, float64(v)), nil
	case *NumericValue:
		return enc.appendNumeric(buf, v), nil
	case StringValue:
		return AppendJSONString(buf, string(v)), nil
	case BytesValue:
		return AppendJSONString(buf, base64.StdEncoding.EncodeToString([]byte(v))), nil
	case DateValue:
		return AppendJSONString(buf, time.Time(v).Format("2006-01-02")), nil
	case DatetimeValue:
		return AppendJSONString(buf, time.Time(v).Format("2006-01-02T15:04:05")+SecondFraction(time.Time(v))), nil
	case TimestampValue:
		t := time.Time(v).UTC()
		return AppendJSONString(buf, t.Format("2006-01-02T15:04:05")+SecondFraction(t)+"Z"), nil
	case TimeValue:
		return AppendJSONString(buf, time.Time(v).Format("15:04:05")+SecondFraction(time.Time(v))), nil
	case *IntervalValue:
		return AppendJSONString(buf, isoInterval(v)), nil
	case *RangeValue:
		return enc.append(buf, &StructValue{Keys: []string{"start", "end"}, Values: []Value{v.Start, v.End}})
	case *ArrayValue:
		return enc.appendArray(buf, v)
	case *StructValue:
		return enc.appendStruct(buf, v)
	}
	s, err := v.ToJSON()
	if err != nil {
		return nil, err
	}
	return append(buf, s...), nil
}

// appendNumber writes a number. One that is wide would lose digits as a
// FLOAT64.
func (enc JSONEncoding) appendNumber(buf []byte, text string, wide bool) []byte {
	if wide && (!enc.Canonical || enc.StringifyWideNumbers) {
		return AppendJSONString(buf, text)
	}
	return append(buf, text...)
}

func (enc JSONEncoding) appendFloat(buf []byte, f float64) []byte {
	switch {
	case math.IsNaN(f):
		return append(buf, `"NaN"`...)
	case math.IsInf(f, 1):
		return append(buf, `"Infinity"`...)
	case math.IsInf(f, -1):
		return append(buf, `"-Infinity"`...)
	case enc.Canonical:
		return append(buf, FormatJSONFloat(f)...)
	case f == 0 && math.Signbit(f):
		return append(buf, "-0"...)
	}
	return append(buf, formatFloat(f)...)
}

func (enc JSONEncoding) appendNumeric(buf []byte, v *NumericValue) []byte {
	text := v.toString()
	if v.IsInt() && new(big.Int).Abs(v.Num()).Cmp(big.NewInt(maxExactInt)) <= 0 {
		return append(buf, text...)
	}
	f, _ := v.Float64()
	back, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', -1, 64))
	exact := ok && back.Cmp(v.Rat) == 0
	if enc.Canonical && !enc.StringifyWideNumbers && !exact {
		return append(buf, FormatJSONFloat(f)...)
	}
	return enc.appendNumber(buf, text, !enc.Canonical || !exact)
}

func (enc JSONEncoding) appendArray(buf []byte, v *ArrayValue) ([]byte, error) {
	buf = append(buf, '[')
	for i, elem := range v.Values {
		if i > 0 {
			buf = append(buf, ',')
		}
		var err error
		if buf, err = enc.append(buf, elem); err != nil {
			return nil, err
		}
	}
	return append(buf, ']'), nil
}

// positionalField is the name that the analyzer's struct literals give a field
// without one.
var positionalField = regexp.MustCompile(`^_field_\d+$`)

func (enc JSONEncoding) appendStruct(buf []byte, v *StructValue) ([]byte, error) {
	keys := make([]string, len(v.Keys))
	order := make([]int, len(v.Keys))
	for i, key := range v.Keys {
		order[i] = i
		if !positionalField.MatchString(key) {
			keys[i] = key
		}
	}
	if enc.Canonical {
		sort.SliceStable(order, func(i, j int) bool { return keys[order[i]] < keys[order[j]] })
	}
	buf = append(buf, '{')
	written := 0
	for n, i := range order {
		if enc.Canonical && n > 0 && keys[i] == keys[order[n-1]] {
			continue
		}
		if written > 0 {
			buf = append(buf, ',')
		}
		written++
		buf = append(AppendJSONString(buf, keys[i]), ':')
		var err error
		if buf, err = enc.append(buf, v.Values[i]); err != nil {
			return nil, err
		}
	}
	return append(buf, '}'), nil
}

// FormatJSONFloat writes a FLOAT64 as a number of a JSON value.
func FormatJSONFloat(f float64) string {
	e := strconv.FormatFloat(f, 'e', -1, 64)
	exp, _ := strconv.Atoi(e[strings.LastIndexByte(e, 'e')+1:])
	if exp < -4 || exp >= 15 {
		return e
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// SecondFraction writes the fraction of a second with three or six digits.
func SecondFraction(t time.Time) string {
	micros := t.Nanosecond() / 1000
	switch {
	case micros == 0:
		return ""
	case micros%1000 == 0:
		return fmt.Sprintf(".%03d", micros/1000)
	}
	return fmt.Sprintf(".%06d", micros)
}

// isoInterval writes an INTERVAL as an ISO 8601 duration.
func isoInterval(v *IntervalValue) string {
	var date, clock strings.Builder
	part := func(b *strings.Builder, n int32, unit byte) {
		if n != 0 {
			b.WriteString(strconv.Itoa(int(n)))
			b.WriteByte(unit)
		}
	}
	part(&date, v.Years, 'Y')
	part(&date, v.Months, 'M')
	part(&date, v.Days, 'D')
	part(&clock, v.Hours, 'H')
	part(&clock, v.Minutes, 'M')
	if nanos := int64(v.Seconds)*1e9 + int64(v.SubSecondNanos); nanos != 0 {
		sign := ""
		if nanos < 0 {
			sign, nanos = "-", -nanos
		}
		seconds := fmt.Sprintf("%d.%09d", nanos/1e9, nanos%1e9)
		seconds = strings.TrimRight(strings.TrimRight(seconds, "0"), ".")
		clock.WriteString(sign + seconds + "S")
	}
	switch {
	case clock.Len() > 0:
		return "P" + date.String() + "T" + clock.String()
	case date.Len() > 0:
		return "P" + date.String()
	}
	return "P0Y"
}

// AppendJSONString appends a quoted JSON string.
func AppendJSONString(buf []byte, s string) []byte {
	buf = append(buf, '"')
	for i := 0; i < len(s); {
		c := s[i]
		if c >= utf8.RuneSelf {
			r, size := utf8.DecodeRuneInString(s[i:])
			switch {
			case r == ' ' || r == ' ':
				buf = fmt.Appendf(buf, `\u%04x`, r)
			default:
				buf = utf8.AppendRune(buf, r)
			}
			i += size
			continue
		}
		i++
		switch c {
		case '"', '\\':
			buf = append(buf, '\\', c)
		case '\b':
			buf = append(buf, `\b`...)
		case '\f':
			buf = append(buf, `\f`...)
		case '\n':
			buf = append(buf, `\n`...)
		case '\r':
			buf = append(buf, `\r`...)
		case '\t':
			buf = append(buf, `\t`...)
		default:
			if c < 0x20 {
				buf = fmt.Appendf(buf, `\u%04x`, c)
			} else {
				buf = append(buf, c)
			}
		}
	}
	return append(buf, '"')
}
