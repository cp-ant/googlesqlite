package helper

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type TimeFormatType int

const (
	FormatTypeDate TimeFormatType = iota
	FormatTypeDatetime
	FormatTypeTime
	FormatTypeTimestamp
)

func (t TimeFormatType) String() string {
	return [...]string{"DATE", "DATETIME", "TIME", "TIMESTAMP"}[t]
}

const (
	dateElements = "AaBbhCDdeFGgJjmQUuVWwxYy"
	timeElements = "HIklMPpRrSTX"
	zoneElements = "Zz"
)

// hasElement reports whether a value of the type has the part that a format
// element stands for.
func (t TimeFormatType) hasElement(element byte) bool {
	switch {
	case strings.IndexByte(dateElements, element) >= 0:
		return t != FormatTypeTime
	case strings.IndexByte(timeElements, element) >= 0:
		return t != FormatTypeDate
	case strings.IndexByte(zoneElements, element) >= 0:
		return t == FormatTypeTimestamp
	case element == 'c' || element == 's':
		return t == FormatTypeDatetime || t == FormatTypeTimestamp
	}
	return strings.IndexByte("nt%", element) >= 0
}

// The elements that stand for others.
var compositeElements = map[byte]string{
	'D': "%m/%d/%y",
	'x': "%m/%d/%y",
	'F': "%Y-%m-%d",
	'R': "%H:%M",
	'r': "%I:%M:%S %p",
	'T': "%H:%M:%S",
	'X': "%H:%M:%S",
	'c': "%a %b %e %H:%M:%S %Y",
}

// secondsElement reads the element %E<digits>S or %E*S, whose text after the
// percent sign starts s. It returns the digits after the decimal point, or -1
// for as many as there are, and the length of the element.
func secondsElement(s string) (digits, length int, ok bool) {
	switch {
	case len(s) < 3 || s[0] != 'E' || s[2] != 'S':
		return 0, 0, false
	case s[1] == '*':
		return -1, 3, true
	case '0' <= s[1] && s[1] <= '9':
		return int(s[1] - '0'), 3, true
	}
	return 0, 0, false
}

// FormatTime formats a time. An element that the type lacks stays as it is.
func FormatTime(format string, t *time.Time, typ TimeFormatType) (string, error) {
	var out strings.Builder
	for {
		text, rest, found := strings.Cut(format, "%")
		out.WriteString(text)
		if !found {
			return out.String(), nil
		}
		length, formatted := formatElement(rest, *t, typ)
		if length == 0 {
			out.WriteByte('%')
		}
		out.WriteString(formatted)
		format = rest[length:]
	}
}

// formatElement formats the element whose text after the percent sign starts
// s, and returns the length of that text, or 0 for an element that is none.
func formatElement(s string, t time.Time, typ TimeFormatType) (int, string) {
	if digits, length, ok := secondsElement(s); ok && typ.hasElement('S') {
		return length, formatSeconds(t, digits)
	}
	switch {
	case s == "":
		return 0, ""
	case strings.HasPrefix(s, "E4Y") && typ.hasElement('Y'):
		return 3, fmt.Sprintf("%04d", t.Year())
	case strings.HasPrefix(s, "Ez") && typ.hasElement('z'):
		return 2, t.Format("-07:00")
	case len(s) > 1 && (s[0] == '-' || s[0] == '_') && typ.hasElement(s[1]):
		return 2, unpadded(formatPart(s[1], t), s[0] == '_')
	case !typ.hasElement(s[0]):
		return 0, ""
	}
	if composite, ok := compositeElements[s[0]]; ok {
		formatted, _ := FormatTime(composite, &t, typ)
		return 1, formatted
	}
	return 1, formatPart(s[0], t)
}

// unpadded replaces the zeros and spaces that a number starts with by spaces
// or by nothing.
func unpadded(s string, spaces bool) string {
	trimmed := strings.TrimLeft(s, "0 ")
	if trimmed == "" {
		trimmed = "0"
	}
	if spaces {
		return strings.Repeat(" ", len(s)-len(trimmed)) + trimmed
	}
	return trimmed
}

func formatSeconds(t time.Time, digits int) string {
	seconds := t.Format("05")
	fraction := fmt.Sprintf("%09d", t.Nanosecond())
	if digits < 0 {
		// A TIMESTAMP has microseconds.
		fraction = strings.TrimRight(fraction[:6], "0")
	} else {
		fraction = fraction[:digits]
	}
	if fraction == "" {
		return seconds
	}
	return seconds + "." + fraction
}

func formatPart(element byte, t time.Time) string {
	isoYear, isoWeek := t.ISOWeek()
	hour12 := (t.Hour()+11)%12 + 1
	switch element {
	case 'A':
		return t.Weekday().String()
	case 'a':
		return t.Weekday().String()[:3]
	case 'B':
		return t.Month().String()
	case 'b', 'h':
		return t.Month().String()[:3]
	case 'C':
		return strconv.Itoa(t.Year() / 100)
	case 'd':
		return fmt.Sprintf("%02d", t.Day())
	case 'e':
		return fmt.Sprintf("%2d", t.Day())
	case 'G':
		return strconv.Itoa(isoYear)
	case 'g':
		return fmt.Sprintf("%02d", isoYear%100)
	case 'H':
		return fmt.Sprintf("%02d", t.Hour())
	case 'I':
		return fmt.Sprintf("%02d", hour12)
	case 'J':
		return fmt.Sprintf("%03d", (isoWeek-1)*7+isoWeekday(t))
	case 'j':
		return fmt.Sprintf("%03d", t.YearDay())
	case 'k':
		return fmt.Sprintf("%2d", t.Hour())
	case 'l':
		return fmt.Sprintf("%2d", hour12)
	case 'M':
		return fmt.Sprintf("%02d", t.Minute())
	case 'm':
		return fmt.Sprintf("%02d", t.Month())
	case 'n':
		return "\n"
	case 'P':
		return t.Format("pm")
	case 'p':
		return t.Format("PM")
	case 'Q':
		return strconv.Itoa(Quarter(t))
	case 'S':
		return fmt.Sprintf("%02d", t.Second())
	case 's':
		return strconv.FormatInt(t.Unix(), 10)
	case 't':
		return "\t"
	case 'U':
		return fmt.Sprintf("%02d", WeekOfYear(t, time.Sunday))
	case 'u':
		return strconv.Itoa(isoWeekday(t))
	case 'V':
		return fmt.Sprintf("%02d", isoWeek)
	case 'W':
		return fmt.Sprintf("%02d", WeekOfYear(t, time.Monday))
	case 'w':
		return strconv.Itoa(int(t.Weekday()))
	case 'Y':
		return strconv.Itoa(t.Year())
	case 'y':
		return fmt.Sprintf("%02d", t.Year()%100)
	case 'Z':
		return zoneName(t)
	case 'z':
		return t.Format("-0700")
	}
	return "%"
}

// zoneName returns the offset of a time's zone, such as UTC-7 or UTC+0530.
func zoneName(t time.Time) string {
	_, seconds := t.Zone()
	if seconds == 0 {
		return "UTC"
	}
	offset := t.Format("-0700")
	sign, hours, minutes := offset[:1], strings.TrimPrefix(offset[1:3], "0"), offset[3:]
	if minutes == "00" {
		return "UTC" + sign + hours
	}
	return "UTC" + offset
}
