package internal

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/goccy/googlesqlite/internal/value"
)

func castToInt64(v value.Value) (value.Value, error) {
	switch v := v.(type) {
	case value.StringValue:
		s := strings.TrimSpace(string(v))
		if s == "" {
			return nil, fmt.Errorf("invalid INT64 value: %q", string(v))
		}
		i, err := value.StringValue(s).ToInt64()
		if err != nil {
			return nil, err
		}
		return value.IntValue(i), nil
	case value.FloatValue:
		// Halfway cases round away from zero.
		f := math.Round(float64(v))
		if !(f >= -(1<<63) && f < 1<<63) {
			return nil, fmt.Errorf("%w: FLOAT64 value %v as INT64", value.ErrOutOfRange, float64(v))
		}
		return value.IntValue(int64(f)), nil
	}
	i, err := v.ToInt64()
	if err != nil {
		return nil, err
	}
	return value.IntValue(i), nil
}

func castToBool(v value.Value) (value.Value, error) {
	switch v := v.(type) {
	case value.IntValue:
		return value.BoolValue(v != 0), nil
	case value.StringValue:
		switch strings.ToLower(strings.TrimSpace(string(v))) {
		case "true":
			return value.BoolValue(true), nil
		case "false":
			return value.BoolValue(false), nil
		}
		return nil, fmt.Errorf("invalid BOOL value: %q", string(v))
	}
	b, err := v.ToBool()
	if err != nil {
		return nil, err
	}
	return value.BoolValue(b), nil
}

func castToFloat64(v value.Value) (value.Value, error) {
	if s, ok := v.(value.StringValue); ok {
		// A text that is out of range is infinite.
		f, err := strconv.ParseFloat(strings.TrimSpace(string(s)), 64)
		if err != nil && !math.IsInf(f, 0) {
			return nil, fmt.Errorf("invalid FLOAT64 value: %q", string(s))
		}
		return value.FloatValue(f), nil
	}
	f, err := v.ToFloat64()
	if err != nil {
		return nil, err
	}
	return value.FloatValue(f), nil
}

func castToString(v value.Value) (value.Value, error) {
	switch v := v.(type) {
	case value.TimestampValue:
		return value.StringValue(v.CanonicalString()), nil
	case value.DatetimeValue:
		t := time.Time(v)
		return value.StringValue(t.Format("2006-01-02 15:04:05") + value.SecondFraction(t)), nil
	case value.TimeValue:
		t := time.Time(v)
		return value.StringValue(t.Format("15:04:05") + value.SecondFraction(t)), nil
	case value.BytesValue:
		if !utf8.ValidString(string(v)) {
			return nil, fmt.Errorf("invalid cast of bytes to UTF8 string")
		}
		return value.StringValue(v), nil
	}
	s, err := v.ToString()
	if err != nil {
		return nil, err
	}
	return value.StringValue(s), nil
}

var numericText = regexp.MustCompile(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d{1,4})?$`)

// maxNumeric is the largest value of NUMERIC.
var maxNumeric = mustParseRat("99999999999999999999999999999.999999999")

func mustParseRat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("invalid number " + s)
	}
	return r
}

func castToNumeric(v value.Value, isBigNumeric bool) (value.Value, error) {
	if s, ok := v.(value.StringValue); ok && !numericText.MatchString(strings.TrimSpace(string(s))) {
		return nil, fmt.Errorf("invalid NUMERIC value: %q", string(s))
	} else if ok {
		v = value.StringValue(strings.TrimSpace(string(s)))
	}
	r, err := v.ToRat()
	if err != nil {
		return nil, err
	}
	n := value.NewNumeric(r, isBigNumeric)
	if !isBigNumeric && new(big.Rat).Abs(n.Rat).Cmp(maxNumeric) > 0 {
		return nil, fmt.Errorf("%w: NUMERIC value", value.ErrOutOfRange)
	}
	return n, nil
}

// castToTime reads the date and time that a value stands for; parse reads
// them from a text.
func castToTime(v value.Value, parse func(string) (time.Time, error)) (time.Time, error) {
	if s, ok := v.(value.StringValue); ok {
		return parse(strings.TrimSpace(string(s)))
	}
	return v.ToTime()
}

func parseTimeOfDay(s string) (time.Time, error) {
	clock, err := value.ParseTimeText(s)
	return time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC).Add(clock), err
}

func parseTimestampInUTC(s string) (time.Time, error) {
	return value.ParseTimestampText(s, time.UTC)
}
