package value

import (
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/goccy/googlesqlite/internal/intervalvalue"
)

type IntervalValue struct {
	*intervalvalue.IntervalValue
}

// parts returns the months, days and nanoseconds of an interval.
func (iv *IntervalValue) parts() (months, days int, nanoseconds int64) {
	return int(iv.Years)*12 + int(iv.Months), int(iv.Days),
		(int64(iv.Hours)*3600+int64(iv.Minutes)*60+int64(iv.Seconds))*1e9 + int64(iv.SubSecondNanos)
}

func newInterval(months, days int, nanoseconds int64) *IntervalValue {
	return &IntervalValue{IntervalValue: (&intervalvalue.IntervalValue{
		Years:          int32(months / 12),
		Months:         int32(months % 12),
		Days:           int32(days),
		Hours:          int32(nanoseconds / int64(time.Hour)),
		Minutes:        int32(nanoseconds % int64(time.Hour) / int64(time.Minute)),
		Seconds:        int32(nanoseconds % int64(time.Minute) / int64(time.Second)),
		SubSecondNanos: int32(nanoseconds % int64(time.Second)),
	})}
}

// addTo adds an interval, or with a sign of -1 its opposite, to a time. The
// day is the last one of the month where the month is too short.
func (iv *IntervalValue) addTo(t time.Time, sign int) time.Time {
	months, days, nanoseconds := iv.parts()
	first := time.Date(t.Year(), t.Month()+time.Month(sign*months), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), lastDay)-1+sign*days).Add(time.Duration(int64(sign) * nanoseconds))
}

func (iv *IntervalValue) combine(v Value, sign int) (Value, error) {
	other, ok := v.(*IntervalValue)
	if !ok {
		return nil, fmt.Errorf("unsupported operator for interval and %T value", v)
	}
	months, days, nanoseconds := iv.parts()
	otherMonths, otherDays, otherNanoseconds := other.parts()
	return newInterval(months+sign*otherMonths, days+sign*otherDays, nanoseconds+int64(sign)*otherNanoseconds), nil
}

func (iv *IntervalValue) Add(v Value) (Value, error) {
	return iv.combine(v, 1)
}

func (iv *IntervalValue) Sub(v Value) (Value, error) {
	return iv.combine(v, -1)
}

func (iv *IntervalValue) Mul(v Value) (Value, error) {
	return nil, fmt.Errorf("unsupported mul operator for interval value")
}

func (iv *IntervalValue) Div(v Value) (Value, error) {
	return nil, fmt.Errorf("unsupported div operator for interval value")
}

// compare compares intervals with months of 30 days and days of 24 hours.
func (iv *IntervalValue) compare(v Value) (int, error) {
	other, ok := v.(*IntervalValue)
	if !ok {
		return 0, fmt.Errorf("unsupported comparison of interval and %T value", v)
	}
	return iv.length().Cmp(other.length()), nil
}

func (iv *IntervalValue) length() *big.Int {
	months, days, nanoseconds := iv.parts()
	length := big.NewInt(int64(months)*30 + int64(days))
	length.Mul(length, big.NewInt(int64(24*time.Hour)))
	return length.Add(length, big.NewInt(nanoseconds))
}

func (iv *IntervalValue) EQ(v Value) (bool, error) {
	c, err := iv.compare(v)
	return c == 0 && err == nil, err
}

func (iv *IntervalValue) GT(v Value) (bool, error) {
	c, err := iv.compare(v)
	return c > 0, err
}

func (iv *IntervalValue) GTE(v Value) (bool, error) {
	c, err := iv.compare(v)
	return c >= 0 && err == nil, err
}

func (iv *IntervalValue) LT(v Value) (bool, error) {
	c, err := iv.compare(v)
	return c < 0, err
}

func (iv *IntervalValue) LTE(v Value) (bool, error) {
	c, err := iv.compare(v)
	return c <= 0 && err == nil, err
}

func (iv *IntervalValue) ToInt64() (int64, error) {
	return 0, fmt.Errorf("unsupported int64 cast for interval value")
}

func (iv *IntervalValue) ToString() (string, error) {
	if iv.Years == 0 && iv.Months < 0 {
		return "-" + iv.String(), nil
	}
	return iv.String(), nil
}

func (iv *IntervalValue) ToBytes() ([]byte, error) {
	s, err := iv.ToString()
	if err != nil {
		return nil, err
	}
	return []byte(s), nil
}

func (iv *IntervalValue) ToFloat64() (float64, error) {
	return 0, fmt.Errorf("unsupported float64 cast for interval value")
}

func (iv *IntervalValue) ToBool() (bool, error) {
	return false, fmt.Errorf("unsupported bool cast for interval value")
}

func (iv *IntervalValue) ToArray() (*ArrayValue, error) {
	return nil, fmt.Errorf("unsupported array cast for interval value")
}

func (iv *IntervalValue) ToStruct() (*StructValue, error) {
	return nil, fmt.Errorf("unsupported struct cast for interval value")
}

func (iv *IntervalValue) ToJSON() (string, error) {
	s, err := iv.ToString()
	if err != nil {
		return "", err
	}
	return strconv.Quote(s), nil
}

func (iv *IntervalValue) ToTime() (time.Time, error) {
	return time.Time{}, fmt.Errorf("unsupported time cast for interval value")
}

func (iv *IntervalValue) ToRat() (*big.Rat, error) {
	return nil, fmt.Errorf("unsupported numeric cast for interval value")
}

func (iv *IntervalValue) Format(verb rune) string {
	s, err := iv.ToString()
	if err != nil {
		return ""
	}
	if verb == 'T' {
		return fmt.Sprintf(`INTERVAL %q YEAR TO SECOND`, s)
	}
	return s
}

func (iv *IntervalValue) Interface() any {
	s, err := iv.ToString()
	if err != nil {
		return nil
	}
	return s
}
