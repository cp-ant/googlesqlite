package json

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/goccy/googlesqlite/internal/value"
)

var errMalformedJSON = errors.New("malformed JSON")

// parsePath splits a JSONPath into its keys. An array subscript is a key too:
// "$.a[0]" and "$.a.0" name the same element. The legacy functions
// (JSON_EXTRACT and its relatives) can quote a key as ['key'] too, the others
// only as "key" (json_functions.md#JSONPath_format).
func parsePath(path string, legacy bool) ([]string, error) {
	rest, ok := strings.CutPrefix(path, "$")
	if !ok {
		return nil, fmt.Errorf("invalid path %q: JSONPath must start with '$'", path)
	}
	var keys []string
	for rest != "" {
		key, n := pathToken(rest, legacy)
		if n == 0 {
			if strings.HasPrefix(rest, "..") || strings.ContainsAny(rest[:1], "*@") || strings.HasPrefix(rest, "[*") || strings.HasPrefix(rest, ".*") {
				return nil, fmt.Errorf("invalid path %q: unsupported operator in JSONPath at: %s", path, rest)
			}
			return nil, fmt.Errorf("invalid path %q: invalid token in JSONPath at: %s", path, rest)
		}
		keys = append(keys, key)
		rest = rest[n:]
	}
	return keys, nil
}

// pathToken reads the path token that s starts with and returns its key and
// its length in bytes, which is 0 if s starts with no token.
func pathToken(s string, legacy bool) (key string, n int) {
	switch s[0] {
	case '.':
		if strings.HasPrefix(s, `."`) {
			key, n, ok := quotedPathKey(s[1:], '"')
			if !ok {
				return "", 0
			}
			return key, n + 1
		}
		end := 1
		for end < len(s) {
			r, size := utf8.DecodeRuneInString(s[end:])
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r) && !strings.ContainsRune("_-:", r) {
				break
			}
			end += size
		}
		if end == 1 {
			return "", 0
		}
		return s[1:end], end
	case '[':
		body := strings.TrimLeft(s[1:], " \t\n\v\f\r")
		if legacy && strings.HasPrefix(body, "'") {
			quoted, n, ok := quotedPathKey(body, '\'')
			if !ok {
				return "", 0
			}
			key, body = quoted, body[n:]
		} else {
			end := strings.IndexFunc(body, func(r rune) bool { return (r < '0' || r > '9') && r != '-' })
			if end <= 0 || strings.Contains(body[1:end], "-") || body[:end] == "-" {
				return "", 0
			}
			key, body = body[:end], body[end:]
		}
		body, ok := strings.CutPrefix(strings.TrimLeft(body, " \t\n\v\f\r"), "]")
		if !ok {
			return "", 0
		}
		return key, len(s) - len(body)
	}
	return "", 0
}

// quotedPathKey reads a quoted key, in which only the quote can be escaped.
func quotedPathKey(s string, quote byte) (key string, n int, ok bool) {
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s) && s[i+1] == quote:
			i++
		case s[i] == quote:
			return strings.ReplaceAll(s[1:i], `\`+string(quote), string(quote)), i + 1, true
		}
	}
	return "", 0, false
}

// extractPath returns the normalized text of the first value in doc that the
// path names. Like BigQuery it reads the document only up to the end of that
// value and accepts some documents that JSON itself does not allow (strings in
// single quotes, trailing commas, unknown escapes). A document that does not
// parse that far has no match.
func extractPath(doc, path string, legacy bool) (text string, found bool, err error) {
	keys, err := parsePath(path, legacy)
	if err != nil {
		return "", false, err
	}
	s := &scanner{doc: doc}
	found, err = s.find(keys)
	if err != nil || !found {
		return "", false, nil
	}
	return string(s.out), true, nil
}

type scanner struct {
	doc string
	pos int
	out []byte
}

func (s *scanner) skipSpace() {
	for s.pos < len(s.doc) {
		switch s.doc[s.pos] {
		case ' ', '\t', '\n', '\v', '\f', '\r':
			s.pos++
		default:
			return
		}
	}
}

// peek returns the next byte that is not white space, 0 at the end.
func (s *scanner) peek() byte {
	s.skipSpace()
	if s.pos == len(s.doc) {
		return 0
	}
	return s.doc[s.pos]
}

func (s *scanner) accept(c byte) bool {
	if s.peek() != c || s.pos == len(s.doc) {
		return false
	}
	s.pos++
	return true
}

// find reads a value. If the keys name a part of it, that part's text goes to
// s.out and the rest of the value stays unread.
func (s *scanner) find(keys []string) (bool, error) {
	if len(keys) == 0 {
		return true, s.value(true)
	}
	switch s.peek() {
	case '{':
		found := false
		err := s.object(func(key string) (bool, error) {
			if key != keys[0] {
				return false, s.value(false)
			}
			var err error
			found, err = s.find(keys[1:])
			return found, err
		})
		return found, err
	case '[':
		want, err := strconv.Atoi(keys[0])
		if err != nil {
			want = -1
		}
		found := false
		err = s.array(func(i int) (bool, error) {
			if i != want {
				return false, s.element(false)
			}
			if c := s.peek(); c == ',' || c == ']' {
				if len(keys) > 1 {
					return false, nil
				}
				found = true
				return true, s.element(true)
			}
			var err error
			found, err = s.find(keys[1:])
			return found, err
		})
		return found, err
	}
	return false, s.value(false)
}

// object reads an object and calls member after each key and its colon.
func (s *scanner) object(member func(key string) (stop bool, err error)) error {
	s.pos++
	for {
		if s.accept('}') {
			return nil
		}
		if c := s.peek(); c != '"' && c != '\'' {
			return errMalformedJSON
		}
		key, err := s.text()
		if err != nil {
			return err
		}
		if !s.accept(':') {
			return errMalformedJSON
		}
		if stop, err := member(key); stop || err != nil {
			return err
		}
		if s.accept('}') {
			return nil
		}
		if !s.accept(',') {
			return errMalformedJSON
		}
	}
}

// array reads an array and calls element before each element.
func (s *scanner) array(element func(i int) (stop bool, err error)) error {
	s.pos++
	for i := 0; ; i++ {
		if s.accept(']') {
			return nil
		}
		if stop, err := element(i); stop || err != nil {
			return err
		}
		if s.accept(']') {
			return nil
		}
		if !s.accept(',') {
			return errMalformedJSON
		}
	}
}

// element reads an array element; one that is left out between two commas is
// a null.
func (s *scanner) element(keep bool) error {
	if c := s.peek(); c == ',' {
		if keep {
			s.out = append(s.out, "null"...)
		}
		return nil
	}
	return s.value(keep)
}

// value reads one value and, if keep is set, appends its compact text to
// s.out. Numbers keep their spelling.
func (s *scanner) value(keep bool) error {
	switch c := s.peek(); c {
	case '{':
		if keep {
			s.out = append(s.out, '{')
		}
		first := true
		err := s.object(func(key string) (bool, error) {
			if keep {
				if !first {
					s.out = append(s.out, ',')
				}
				first = false
				s.out = append(value.AppendJSONString(s.out, key), ':')
			}
			return false, s.value(keep)
		})
		if keep {
			s.out = append(s.out, '}')
		}
		return err
	case '[':
		if keep {
			s.out = append(s.out, '[')
		}
		err := s.array(func(i int) (bool, error) {
			if keep && i > 0 {
				s.out = append(s.out, ',')
			}
			return false, s.element(keep)
		})
		if keep {
			s.out = append(s.out, ']')
		}
		return err
	case '"', '\'':
		text, err := s.text()
		if keep && err == nil {
			s.out = value.AppendJSONString(s.out, text)
		}
		return err
	}
	rest := s.doc[s.pos:]
	n := numberLen(rest)
	for _, word := range []string{"true", "false", "null"} {
		if strings.HasPrefix(rest, word) {
			n = len(word)
		}
	}
	if n == 0 {
		return errMalformedJSON
	}
	if keep {
		s.out = append(s.out, rest[:n]...)
	}
	s.pos += n
	return nil
}

// numberLen returns the length of the number that s starts with, or 0.
func numberLen(s string) int {
	digits := func(i int) int {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i
	}
	start := 0
	if strings.HasPrefix(s, "-") {
		start = 1
	}
	end := digits(start)
	if end == start {
		return 0
	}
	if s[start] == '0' {
		end = start + 1
	}
	if end < len(s) && s[end] == '.' {
		frac := digits(end + 1)
		if frac == end+1 {
			return 0
		}
		end = frac
	}
	if end < len(s) && (s[end] == 'e' || s[end] == 'E') {
		exp := end + 1
		if exp < len(s) && (s[exp] == '+' || s[exp] == '-') {
			exp++
		}
		last := digits(exp)
		if last == exp {
			return 0
		}
		end = last
	}
	return end
}

// text reads a quoted string and returns what it stands for.
func (s *scanner) text() (string, error) {
	quote := s.doc[s.pos]
	s.pos++
	if end := strings.IndexAny(s.doc[s.pos:], string(quote)+`\`); end >= 0 && s.doc[s.pos+end] == quote {
		text := s.doc[s.pos : s.pos+end]
		s.pos += end + 1
		return text, nil
	}
	var buf []byte
	for s.pos < len(s.doc) {
		c := s.doc[s.pos]
		s.pos++
		if c == quote {
			return string(buf), nil
		}
		if c != '\\' {
			buf = append(buf, c)
			continue
		}
		if s.pos == len(s.doc) {
			break
		}
		c = s.doc[s.pos]
		s.pos++
		switch c {
		case 'b':
			buf = append(buf, '\b')
		case 'f':
			buf = append(buf, '\f')
		case 'n':
			buf = append(buf, '\n')
		case 'r':
			buf = append(buf, '\r')
		case 't':
			buf = append(buf, '\t')
		case 'v':
			buf = append(buf, '\v')
		case 'u':
			code, n := s.escapedRune(16, 4)
			if n != 4 {
				return "", errMalformedJSON
			}
			// A surrogate stands for no character, and BigQuery does not
			// combine a pair of them. AppendRune writes U+FFFD for each.
			buf = utf8.AppendRune(buf, code)
		case 'x':
			code, n := s.escapedRune(16, 2)
			if n == 0 {
				return "", errMalformedJSON
			}
			buf = utf8.AppendRune(buf, code)
		case '0', '1', '2', '3', '4', '5', '6', '7':
			s.pos--
			code, _ := s.escapedRune(8, 3)
			buf = utf8.AppendRune(buf, code)
		default:
			buf = append(buf, c)
		}
	}
	return "", errMalformedJSON
}

// escapedRune reads up to n digits of a character's code.
func (s *scanner) escapedRune(base, n int) (code rune, read int) {
	for read < n && s.pos < len(s.doc) {
		digit, err := strconv.ParseUint(s.doc[s.pos:s.pos+1], base, 8)
		if err != nil {
			break
		}
		code = code*rune(base) + rune(digit)
		s.pos++
		read++
	}
	return code, read
}

// scalarText returns what JSON_VALUE makes of a normalized value: the text of
// a scalar, and nothing for a null, an object or an array.
func scalarText(text string) (string, bool, error) {
	switch {
	case text == "null", strings.HasPrefix(text, "{"), strings.HasPrefix(text, "["):
		return "", false, nil
	case strings.HasPrefix(text, `"`):
		var s string
		if err := json.Unmarshal([]byte(text), &s); err != nil {
			return "", false, err
		}
		return s, true, nil
	}
	return text, true, nil
}

func extractScalar(doc, path string, legacy bool) (value.Value, error) {
	text, found, err := extractPath(doc, path, legacy)
	if err != nil || !found {
		return nil, err
	}
	scalar, ok, err := scalarText(text)
	if err != nil || !ok {
		return nil, err
	}
	return value.StringValue(scalar), nil
}

// extractStringArray returns an array of scalars as strings, and NULL for a
// value that is not such an array.
func extractStringArray(doc, path string, legacy bool) (value.Value, error) {
	text, found, err := extractPath(doc, path, legacy)
	if err != nil || !found || !strings.HasPrefix(text, "[") {
		return nil, err
	}
	var elems []json.RawMessage
	if err := json.Unmarshal([]byte(text), &elems); err != nil {
		return nil, err
	}
	ret := &value.ArrayValue{}
	for _, elem := range elems {
		scalar, ok, err := scalarText(string(elem))
		if err != nil {
			return nil, err
		}
		switch {
		case ok:
			ret.Values = append(ret.Values, value.StringValue(scalar))
		case string(elem) == "null":
			ret.Values = append(ret.Values, nil)
		default:
			return nil, nil
		}
	}
	return ret, nil
}
