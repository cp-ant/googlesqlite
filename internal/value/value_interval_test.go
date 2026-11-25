package value_test

import (
	"testing"

	"github.com/goccy/googlesqlite/internal/intervalvalue"
	"github.com/goccy/googlesqlite/internal/value"
)

// TestIntervalValue covers IntervalValue's arithmetic,
// the conversion stubs that return errors, and ToString / ToJSON
// formatting including the negative-month sign-fixup branch.
func TestIntervalValue(t *testing.T) {
	t.Parallel()

	iv := &value.IntervalValue{IntervalValue: &intervalvalue.IntervalValue{Months: 2, Days: 3}}

	t.Run("arithmetic", func(t *testing.T) {
		sum, err := iv.Add(&value.IntervalValue{IntervalValue: &intervalvalue.IntervalValue{Months: 11, Hours: 5}})
		if err != nil {
			t.Fatal(err)
		}
		if s, _ := sum.ToString(); s != "1-1 3 5:0:0" {
			t.Fatalf("Add: %s", s)
		}
		difference, err := iv.Sub(iv)
		if err != nil {
			t.Fatal(err)
		}
		if s, _ := difference.ToString(); s != "0-0 0 0:0:0" {
			t.Fatalf("Sub: %s", s)
		}
		if _, err := iv.Add(value.IntValue(1)); err == nil {
			t.Fatal("Add of an integer")
		}
		if _, err := iv.Mul(iv); err == nil {
			t.Fatal("Mul")
		}
		if _, err := iv.Div(iv); err == nil {
			t.Fatal("Div")
		}
	})

	t.Run("comparison takes 30 days for a month and 24 hours for a day", func(t *testing.T) {
		month := &value.IntervalValue{IntervalValue: &intervalvalue.IntervalValue{Months: 1}}
		hours := &value.IntervalValue{IntervalValue: &intervalvalue.IntervalValue{Hours: 30 * 24}}
		if equal, err := month.EQ(hours); err != nil || !equal {
			t.Fatalf("EQ: %v, %v", equal, err)
		}
		if greater, err := iv.GT(month); err != nil || !greater {
			t.Fatalf("GT: %v, %v", greater, err)
		}
		if greater, err := month.GTE(hours); err != nil || !greater {
			t.Fatalf("GTE: %v, %v", greater, err)
		}
		if less, err := iv.LT(month); err != nil || less {
			t.Fatalf("LT: %v, %v", less, err)
		}
		if less, err := month.LTE(iv); err != nil || !less {
			t.Fatalf("LTE: %v, %v", less, err)
		}
		if _, err := iv.LT(value.IntValue(1)); err == nil {
			t.Fatal("LT of an integer")
		}
	})

	t.Run("ToInt64/Float64/Bool/Array/Struct/Time/Rat error", func(t *testing.T) {
		if _, err := iv.ToInt64(); err == nil {
			t.Fatal("ToInt64")
		}
		if _, err := iv.ToFloat64(); err == nil {
			t.Fatal("ToFloat64")
		}
		if _, err := iv.ToBool(); err == nil {
			t.Fatal("ToBool")
		}
		if _, err := iv.ToArray(); err == nil {
			t.Fatal("ToArray")
		}
		if _, err := iv.ToStruct(); err == nil {
			t.Fatal("ToStruct")
		}
		if _, err := iv.ToTime(); err == nil {
			t.Fatal("ToTime")
		}
		if _, err := iv.ToRat(); err == nil {
			t.Fatal("ToRat")
		}
	})

	t.Run("ToString/ToBytes/ToJSON", func(t *testing.T) {
		s, _ := iv.ToString()
		if s == "" {
			t.Fatal("ToString empty")
		}
		b, _ := iv.ToBytes()
		if string(b) != s {
			t.Fatalf("ToBytes mismatch: %s vs %s", b, s)
		}
		j, _ := iv.ToJSON()
		// JSON is the string in quotes
		if len(j) < 2 || j[0] != '"' || j[len(j)-1] != '"' {
			t.Fatalf("ToJSON not quoted: %s", j)
		}
	})

	t.Run("ToString negative months fix-up", func(t *testing.T) {
		// Years==0 && Months<0 triggers the leading-minus branch.
		neg := &value.IntervalValue{IntervalValue: &intervalvalue.IntervalValue{Months: -1}}
		s, _ := neg.ToString()
		if s == "" || s[0] != '-' {
			t.Fatalf("ToString negative: %q", s)
		}
	})

	t.Run("Format/Interface", func(t *testing.T) {
		if iv.Format('t') == "" {
			t.Fatal("Format empty")
		}
		if iv.Interface() == nil {
			t.Fatal("Interface nil")
		}
	})
}
