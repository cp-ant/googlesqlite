package value

import (
	"fmt"
	"math/big"
	"strings"
	"time"
)

type NumericValue struct {
	*big.Rat
	IsBigNumeric bool
}

// The digits of NUMERIC and BIGNUMERIC after the decimal point.
const (
	numericScale    = 9
	bigNumericScale = 38
)

// NewNumeric returns the NUMERIC or BIGNUMERIC that a number rounds to.
func NewNumeric(r *big.Rat, isBigNumeric bool) *NumericValue {
	return &NumericValue{Rat: RoundRat(r, numericDigits(isBigNumeric)), IsBigNumeric: isBigNumeric}
}

func numericDigits(isBigNumeric bool) int {
	if isBigNumeric {
		return bigNumericScale
	}
	return numericScale
}

// RoundRat rounds a number to a decimal place, half away from zero.
func RoundRat(r *big.Rat, digits int) *big.Rat {
	half := big.NewRat(1, 2)
	if r.Sign() < 0 {
		half.Neg(half)
	}
	return TruncateRat(new(big.Rat).Add(r, half.Quo(half, decimalUnit(digits))), digits)
}

// TruncateRat rounds a number to a decimal place, towards zero.
func TruncateRat(r *big.Rat, digits int) *big.Rat {
	unit := decimalUnit(digits)
	scaled := new(big.Rat).Mul(r, unit)
	whole := new(big.Rat).SetInt(new(big.Int).Quo(scaled.Num(), scaled.Denom()))
	return whole.Quo(whole, unit)
}

// decimalUnit returns ten to the power of digits.
func decimalUnit(digits int) *big.Rat {
	places := digits
	if places < 0 {
		places = -places
	}
	unit := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil))
	if digits < 0 {
		unit.Inv(unit)
	}
	return unit
}

// arithmetic applies f to two numbers. The result is BIGNUMERIC if either is.
func (nv *NumericValue) arithmetic(v Value, f func(z, x, y *big.Rat) *big.Rat) (Value, error) {
	y, err := v.ToRat()
	if err != nil {
		return nil, err
	}
	isBig := nv.IsBigNumeric
	if other, ok := v.(*NumericValue); ok && other.IsBigNumeric {
		isBig = true
	}
	return NewNumeric(f(new(big.Rat), nv.Rat, y), isBig), nil
}

func (nv *NumericValue) Add(v Value) (Value, error) {
	return nv.arithmetic(v, (*big.Rat).Add)
}

func (nv *NumericValue) Sub(v Value) (Value, error) {
	return nv.arithmetic(v, (*big.Rat).Sub)
}

func (nv *NumericValue) Mul(v Value) (Value, error) {
	return nv.arithmetic(v, (*big.Rat).Mul)
}

func (nv *NumericValue) Div(v Value) (Value, error) {
	if y, err := v.ToRat(); err == nil && y.Sign() == 0 {
		return nil, fmt.Errorf("NumericValue.Div: division by zero: %s / 0", nv.toString())
	}
	return nv.arithmetic(v, (*big.Rat).Quo)
}

func (nv *NumericValue) EQ(v Value) (bool, error) {
	x := nv.Rat
	y, err := v.ToRat()
	if err != nil {
		return false, err
	}
	return x.Cmp(y) == 0, nil
}

func (nv *NumericValue) GT(v Value) (bool, error) {
	x := nv.Rat
	y, err := v.ToRat()
	if err != nil {
		return false, err
	}
	return x.Cmp(y) > 0, nil
}

func (nv *NumericValue) GTE(v Value) (bool, error) {
	x := nv.Rat
	y, err := v.ToRat()
	if err != nil {
		return false, err
	}
	return x.Cmp(y) >= 0, nil
}

func (nv *NumericValue) LT(v Value) (bool, error) {
	x := nv.Rat
	y, err := v.ToRat()
	if err != nil {
		return false, err
	}
	return x.Cmp(y) < 0, nil
}

func (nv *NumericValue) LTE(v Value) (bool, error) {
	x := nv.Rat
	y, err := v.ToRat()
	if err != nil {
		return false, err
	}
	return x.Cmp(y) <= 0, nil
}

func (nv *NumericValue) ToInt64() (int64, error) {
	n := RoundRat(nv.Rat, 0).Num()
	if !n.IsInt64() {
		return 0, fmt.Errorf("int64 out of range: %s", nv.toString())
	}
	return n.Int64(), nil
}

func (nv *NumericValue) toString() string {
	var v string
	if nv.IsBigNumeric {
		v = nv.FloatString(38)
	} else {
		v = nv.FloatString(9)
	}
	v = strings.TrimRight(v, "0")
	v = strings.TrimRight(v, ".")
	return v
}

func (nv *NumericValue) ToString() (string, error) {
	return nv.toString(), nil
}

func (nv *NumericValue) ToBytes() ([]byte, error) {
	return []byte(nv.toString()), nil
}

func (nv *NumericValue) ToFloat64() (float64, error) {
	f, _ := nv.Float64()
	return f, nil
}

func (nv *NumericValue) ToBool() (bool, error) {
	v := nv.Rat.Num().Int64()
	switch v {
	case 1:
		return true, nil
	case 0:
		return false, nil
	}
	return false, fmt.Errorf("failed to convert numeric value to bool type")
}

func (nv *NumericValue) ToArray() (*ArrayValue, error) {
	return nil, fmt.Errorf("failed to convert array from numeric value")
}

func (nv *NumericValue) ToStruct() (*StructValue, error) {
	return nil, fmt.Errorf("failed to convert struct from numeric value")
}

func (nv *NumericValue) ToJSON() (string, error) {
	return nv.toString(), nil
}

func (nv *NumericValue) ToTime() (time.Time, error) {
	return time.Time{}, fmt.Errorf("failed to convert time.Time from numeric value")
}

func (nv *NumericValue) ToRat() (*big.Rat, error) {
	return nv.Rat, nil
}

func (nv *NumericValue) Format(verb rune) string {
	if verb == 'T' {
		name := "NUMERIC"
		if nv.IsBigNumeric {
			name = "BIGNUMERIC"
		}
		return fmt.Sprintf("%s %q", name, nv.toString())
	}
	return nv.toString()
}

func (nv *NumericValue) Interface() any {
	return nv.String()
}
