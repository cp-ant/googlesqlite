package string

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func toUpper(s string) string {
	if isASCII(s) {
		return strings.ToUpper(s)
	}
	return cases.Upper(language.Und).String(s)
}

func toLower(s string) string {
	if isASCII(s) {
		return strings.ToLower(s)
	}
	return cases.Lower(language.Und).String(s)
}

// BYTES are ASCII text: the other bytes have no case.
func toUpperBytes(b []byte) []byte {
	return mapBytes(b, 'a', 'z', 'A')
}

func toLowerBytes(b []byte) []byte {
	return mapBytes(b, 'A', 'Z', 'a')
}

func mapBytes(b []byte, first, last, to byte) []byte {
	mapped := make([]byte, len(b))
	for i, c := range b {
		if first <= c && c <= last {
			c += to - first
		}
		mapped[i] = c
	}
	return mapped
}
