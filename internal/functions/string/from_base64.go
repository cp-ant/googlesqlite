package string

import (
	"encoding/base64"
	"strings"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func FROM_BASE64(v string) (value.Value, error) {
	// BigQuery takes a text without its padding, and ignores white space.
	v = strings.TrimRight(strings.Join(strings.Fields(v), ""), "=")
	b, err := base64.RawStdEncoding.DecodeString(v)
	if err != nil {
		return nil, err
	}
	return value.BytesValue(b), nil
}

var BindFromBase64 = helper.Scalar1(func(a value.Value) (value.Value, error) {
	v, err := a.ToString()
	if err != nil {
		return nil, err
	}
	return FROM_BASE64(v)
})
