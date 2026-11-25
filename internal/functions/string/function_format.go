package string

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

// formatSpec is one format specifier: %[flags][width][.precision]verb.
type formatSpec struct {
	minus, plus, space, sharp, zero, quote bool

	width        int
	precision    int // -1 when the specifier gives none
	widthArg     bool
	precisionArg bool
	verb         byte
}

// parseFormatSpec reads the specifier that follows a % and returns the rest
// of the format string.
func parseFormatSpec(s string) (*formatSpec, string, error) {
	spec := &formatSpec{precision: -1}
flags:
	for s != "" {
		switch s[0] {
		case '-':
			spec.minus = true
		case '+':
			spec.plus = true
		case ' ':
			spec.space = true
		case '#':
			spec.sharp = true
		case '0':
			spec.zero = true
		case '\'':
			spec.quote = true
		default:
			break flags
		}
		s = s[1:]
	}
	var err error
	if spec.width, spec.widthArg, s, err = parseFormatNumber(s); err != nil {
		return nil, "", err
	}
	if strings.HasPrefix(s, ".") {
		if spec.precision, spec.precisionArg, s, err = parseFormatNumber(s[1:]); err != nil {
			return nil, "", err
		}
	}
	if s == "" {
		return nil, "", fmt.Errorf("invalid format")
	}
	spec.verb = s[0]
	if !strings.ContainsRune("diouxXfFeEgGpPstT%", rune(spec.verb)) {
		r, _ := utf8.DecodeRuneInString(s)
		return nil, "", fmt.Errorf("unexpected format type %%%c", r)
	}
	return spec, s[1:], nil
}

// parseFormatNumber reads a width or precision, which is * when an argument
// gives it.
func parseFormatNumber(s string) (num int, fromArg bool, rest string, err error) {
	if strings.HasPrefix(s, "*") {
		return 0, true, s[1:], nil
	}
	n := 0
	for n < len(s) && '0' <= s[n] && s[n] <= '9' {
		n++
	}
	if n == 0 {
		return 0, false, s, nil
	}
	num, err = strconv.Atoi(s[:n])
	return num, false, s[n:], err
}

// parseFormat reports isNull when a NULL argument makes the whole result
// NULL; %t and %T render a NULL value as the text NULL instead.
func parseFormat(format string, args ...value.Value) (result string, isNull bool, err error) {
	var out strings.Builder
	next := func() (value.Value, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("not enough arguments for format")
		}
		arg := args[0]
		args = args[1:]
		return arg, nil
	}
	for {
		text, rest, found := strings.Cut(format, "%")
		out.WriteString(text)
		if !found {
			break
		}
		spec, rest, err := parseFormatSpec(rest)
		if err != nil {
			return "", false, err
		}
		format = rest
		if spec.verb == '%' {
			out.WriteByte('%')
			continue
		}
		if spec.widthArg {
			arg, err := next()
			if err != nil || arg == nil {
				return "", true, err
			}
			if spec.width, err = formatNumberArg(arg, "width"); err != nil {
				return "", false, err
			}
			if spec.width < 0 {
				spec.minus, spec.width = true, -spec.width
			}
		}
		if spec.precisionArg {
			arg, err := next()
			if err != nil || arg == nil {
				return "", true, err
			}
			if spec.precision, err = formatNumberArg(arg, "precision"); err != nil {
				return "", false, err
			}
			spec.precision = max(spec.precision, -1)
		}
		arg, err := next()
		if err != nil {
			return "", false, err
		}
		if arg == nil && spec.verb != 't' && spec.verb != 'T' {
			return "", true, nil
		}
		s, err := spec.format(arg)
		if err != nil {
			return "", false, fmt.Errorf("invalid argument type: %w", err)
		}
		out.WriteString(s)
	}
	return out.String(), false, nil
}

func formatNumberArg(arg value.Value, name string) (int, error) {
	if _, ok := arg.(value.IntValue); !ok {
		return 0, fmt.Errorf("%s type required int64 value. but specified %T", name, arg)
	}
	i64, err := arg.ToInt64()
	if err != nil {
		return 0, err
	}
	return helper.SafeInt(i64)
}

func (f *formatSpec) format(arg value.Value) (string, error) {
	switch f.verb {
	case 'd', 'i', 'u', 'o', 'x', 'X':
		v, ok := arg.(value.IntValue)
		if !ok {
			return "", fmt.Errorf("integer format (%%%c) required int64 type", f.verb)
		}
		return f.integer(int64(v)), nil
	case 'f', 'F', 'e', 'E', 'g', 'G':
		switch v := arg.(type) {
		case value.FloatValue:
			return f.float(float64(v)), nil
		case *value.NumericValue:
			return f.number(v.Sign() < 0, ratDigits(new(big.Rat).Abs(v.Rat))), nil
		}
		return "", fmt.Errorf("decimal format (%%%c) required float64 or numeric or bignumeric type", f.verb)
	case 'p', 'P':
		v, ok := arg.(value.JsonValue)
		if !ok {
			return "", fmt.Errorf("printable string format (%%%c) required json type", f.verb)
		}
		var text bytes.Buffer
		if f.verb == 'P' {
			err := json.Indent(&text, []byte(v), "", "  ")
			return f.text(text.String()), err
		}
		err := json.Compact(&text, []byte(v))
		return f.text(text.String()), err
	case 's':
		v, ok := arg.(value.StringValue)
		if !ok {
			return "", fmt.Errorf("string of characters format (%%s) required string type")
		}
		return f.text(string(v)), nil
	}
	if arg == nil {
		return f.text("NULL"), nil
	}
	return f.text(arg.Format(rune(f.verb))), nil
}

// text truncates a string to the precision and pads it to the width.
func (f *formatSpec) text(s string) string {
	if f.precision >= 0 && utf8.RuneCountInString(s) > f.precision {
		s = string([]rune(s)[:f.precision])
	}
	return f.pad("", s, false)
}

// pad fills a value up to the width, between its sign and its digits when
// zeros fill it.
func (f *formatSpec) pad(sign, s string, zeros bool) string {
	fill := f.width - utf8.RuneCountInString(sign) - utf8.RuneCountInString(s)
	switch {
	case fill <= 0:
		return sign + s
	case f.minus:
		return sign + s + strings.Repeat(" ", fill)
	case zeros && f.zero:
		return sign + strings.Repeat("0", fill) + s
	}
	return strings.Repeat(" ", fill) + sign + s
}

func (f *formatSpec) sign(negative bool) string {
	switch {
	case negative:
		return "-"
	case f.plus:
		return "+"
	case f.space:
		return " "
	}
	return ""
}

func (f *formatSpec) integer(v int64) string {
	magnitude := uint64(v)
	if v < 0 {
		magnitude = -magnitude
	}
	base, group, separator, prefix := 10, 3, ",", ""
	switch f.verb {
	case 'o':
		base, group, prefix = 8, 4, "0"
	case 'x', 'X':
		base, group, separator, prefix = 16, 4, ":", "0x"
	}
	digits := strconv.FormatUint(magnitude, base)
	if f.precision >= 0 {
		if magnitude == 0 {
			digits = ""
		}
		if missing := f.precision - len(digits); missing > 0 {
			digits = strings.Repeat("0", missing) + digits
		}
	}
	if f.quote {
		digits = groupDigits(digits, group, separator)
	}
	sign := f.sign(v < 0)
	if f.sharp && magnitude != 0 && base != 10 && (base != 8 || digits[0] != '0') {
		sign += prefix
	}
	if f.verb == 'X' {
		sign, digits = strings.ToUpper(sign), strings.ToUpper(digits)
	}
	return f.pad(sign, digits, f.precision < 0)
}

func groupDigits(digits string, size int, separator string) string {
	var out strings.Builder
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%size == 0 {
			out.WriteString(separator)
		}
		out.WriteByte(digits[i])
	}
	return out.String()
}

func (f *formatSpec) float(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		s := "inf"
		if math.IsNaN(v) {
			s = "nan"
		}
		if f.verb == 'F' || f.verb == 'E' || f.verb == 'G' {
			s = strings.ToUpper(s)
		}
		return f.pad(f.sign(v < 0), s, false)
	}
	return f.number(math.Signbit(v), floatDigits(math.Abs(v)))
}

// decimalDigits returns the first n significant digits of a number, rounded
// half away from zero, and the exponent of the first one. The digits are
// empty for the number 0 and may be when n is not positive.
type decimalDigits func(n func(exponent int) int) (digits string, exponent int)

func (f *formatSpec) number(negative bool, decimal decimalDigits) string {
	precision := f.precision
	if precision < 0 {
		precision = 6
	}
	var s string
	switch f.verb {
	case 'f', 'F':
		s = f.decimalNotation(decimal, precision)
	case 'e', 'E':
		s = f.scientificNotation(decimal, precision)
	default:
		precision = max(precision, 1)
		_, exponent := decimal(func(int) int { return precision })
		if exponent < -4 || exponent >= precision {
			s = f.scientificNotation(decimal, precision-1)
			mantissa, power, _ := strings.Cut(s, "e")
			s = f.trimZeros(mantissa) + "e" + power
		} else {
			s = f.trimZeros(f.decimalNotation(decimal, precision-1-exponent))
		}
	}
	if f.verb == 'E' || f.verb == 'G' {
		s = strings.ToUpper(s)
	}
	return f.pad(f.sign(negative), s, true)
}

func (f *formatSpec) trimZeros(s string) string {
	if f.sharp || !strings.Contains(s, ".") {
		return s
	}
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

func (f *formatSpec) decimalNotation(decimal decimalDigits, precision int) string {
	digits, exponent := decimal(func(exponent int) int { return exponent + 1 + precision })
	if digits == "" {
		exponent = -precision - 1
	}
	if exponent < 0 {
		digits = strings.Repeat("0", -exponent) + digits
		exponent = 0
	}
	if missing := exponent + 1 + precision - len(digits); missing > 0 {
		digits += strings.Repeat("0", missing)
	}
	whole, fraction := digits[:exponent+1], digits[exponent+1:exponent+1+precision]
	if f.quote {
		whole = groupDigits(whole, 3, ",")
	}
	if fraction != "" || f.sharp {
		whole += "."
	}
	return whole + fraction
}

func (f *formatSpec) scientificNotation(decimal decimalDigits, precision int) string {
	digits, exponent := decimal(func(int) int { return precision + 1 })
	if missing := precision + 1 - len(digits); missing > 0 {
		digits += strings.Repeat("0", missing)
	}
	s := digits[:1]
	if precision > 0 || f.sharp {
		s += "."
	}
	return fmt.Sprintf("%s%se%+03d", s, digits[1:precision+1], exponent)
}

// ratDigits returns the digits of a NUMERIC, which are exact.
func ratDigits(v *big.Rat) decimalDigits {
	text := v.FloatString(38)
	whole, fraction, _ := strings.Cut(text, ".")
	all := strings.TrimLeft(whole+fraction, "0")
	exponent := len(all) - len(fraction) - 1
	all = strings.TrimRight(all, "0")
	return func(n func(int) int) (string, int) {
		if all == "" {
			return "", 0
		}
		return roundDigits(all, exponent, n(exponent))
	}
}

func roundDigits(digits string, exponent, n int) (string, int) {
	if n < 0 || n >= len(digits) {
		if n < 0 {
			return "", exponent
		}
		return digits, exponent
	}
	return incrementDigits([]byte(digits[:n]), exponent, digits[n] >= '5')
}

func incrementDigits(digits []byte, exponent int, increment bool) (string, int) {
	if !increment {
		return string(digits), exponent
	}
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < '9' {
			digits[i]++
			return string(digits), exponent
		}
		digits[i] = '0'
	}
	return "1" + string(digits), exponent + 1
}

// floatDigits returns the digits of a FLOAT64. BigQuery scales the number by
// a power of ten in FLOAT64 arithmetic and then takes one digit at a time, so
// a tie such as 0.35 rounds up although the number is below 0.35.
func floatDigits(v float64) decimalDigits {
	if v == 0 {
		return func(func(int) int) (string, int) { return "", 0 }
	}
	shortest := strconv.FormatFloat(v, 'e', -1, 64)
	mantissa, power, _ := strings.Cut(shortest, "e")
	exponent, _ := strconv.Atoi(power)
	return func(count func(int) int) (string, int) {
		n := count(exponent)
		if n < 0 {
			return "", exponent
		}
		if n > 15 {
			return roundDigits(strings.Replace(mantissa, ".", "", 1), exponent, n)
		}
		scaled, exponent := v*math.Pow(10, float64(-exponent)), exponent
		if exponent < -300 {
			scaled = v * 1e300 * math.Pow(10, float64(-exponent-300))
		}
		if scaled >= 10 {
			scaled, exponent = scaled/10, exponent+1
			n = count(exponent)
		} else if scaled < 1 {
			scaled, exponent = scaled*10, exponent-1
			n = count(exponent)
		}
		digits := make([]byte, 0, n)
		for range n {
			digit := math.Floor(scaled)
			digits = append(digits, '0'+byte(digit))
			scaled = (scaled - digit) * 10
		}
		return incrementDigits(digits, exponent, scaled >= 5)
	}
}
