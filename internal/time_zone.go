package internal

import (
	"fmt"
	"unsafe"

	googlesql "github.com/goccy/go-googlesql"
)

// utcTimeZone returns UTC as the analyzer's type of a time zone. The library
// has no constructor for one. A zone is a pointer to its rules, and the null
// pointer is UTC, so the zero that a new sequence starts with is UTC too. The
// handles of the two types are alike.
func utcTimeZone() (*googlesql.TimeZone, error) {
	zero, err := googlesql.NewSequenceNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to make a time zone: %w", err)
	}
	return (*googlesql.TimeZone)(unsafe.Pointer(zero)), nil
}
