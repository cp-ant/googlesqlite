package value

import (
	"bytes"
	"fmt"
	"strings"
)

// quoteLiteral returns a GoogleSQL literal. It is in double quotes unless the
// text holds only those.
func quoteLiteral(s []byte, escape func(out *strings.Builder, b byte)) string {
	quote := byte('"')
	if bytes.IndexByte(s, '"') >= 0 && bytes.IndexByte(s, '\'') < 0 {
		quote = '\''
	}
	var out strings.Builder
	out.WriteByte(quote)
	for i := range s {
		if s[i] == quote {
			out.WriteByte('\\')
			out.WriteByte(quote)
			continue
		}
		escape(&out, s[i])
	}
	out.WriteByte(quote)
	return out.String()
}

func quoteText(s string) string {
	return quoteLiteral([]byte(s), escapeTextByte)
}

// escapeTextByte leaves the bytes of a UTF-8 sequence as they are.
func escapeTextByte(out *strings.Builder, b byte) {
	switch {
	case b == '\n':
		out.WriteString(`\n`)
	case b == '\r':
		out.WriteString(`\r`)
	case b == '\t':
		out.WriteString(`\t`)
	case b >= 0x80:
		out.WriteByte(b)
	default:
		escapeByte(out, b)
	}
}

func escapeByte(out *strings.Builder, b byte) {
	switch {
	case b == '\\':
		out.WriteString(`\\`)
	case b < ' ' || b >= 0x7f:
		fmt.Fprintf(out, `\x%02x`, b)
	default:
		out.WriteByte(b)
	}
}
