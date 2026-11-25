package numeric

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func PARSE_NUMERIC(numeric string) (value.Value, error) {
	return parse(numeric, false)
}

// parse reads a number that may have commas in its whole part, and spaces
// around it and its sign.
func parse(text string, isBigNumeric bool) (value.Value, error) {
	number := strings.TrimSpace(text)
	sign := ""
	if strings.HasPrefix(number, "-") || strings.HasPrefix(number, "+") {
		sign, number = number[:1], strings.TrimSpace(number[1:])
	} else if strings.HasSuffix(number, "-") || strings.HasSuffix(number, "+") {
		sign, number = number[len(number)-1:], strings.TrimSpace(number[:len(number)-1])
	}
	whole, fraction, hasPoint := strings.Cut(number, ".")
	number = strings.ReplaceAll(whole, ",", "")
	if hasPoint {
		number += "." + fraction
	}
	r := new(big.Rat)
	if strings.ContainsAny(number, "/_xXoObB") {
		return nil, fmt.Errorf("unexpected numeric literal: %s", text)
	}
	if _, ok := r.SetString(sign + number); !ok {
		return nil, fmt.Errorf("unexpected numeric literal: %s", text)
	}
	return value.NewNumeric(r, isBigNumeric), nil
}

var BindParseNumeric = helper.Scalar1(func(a value.Value) (value.Value, error) {
	numeric, err := a.ToString()
	if err != nil {
		return nil, err
	}
	return PARSE_NUMERIC(numeric)
})
