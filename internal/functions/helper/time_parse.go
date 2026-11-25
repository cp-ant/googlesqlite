package helper

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/goccy/googlesqlite/internal/value"
)

// ParseTimeFormat parses a text by a format, as a civil time in UTC unless
// the text names a time zone.
func ParseTimeFormat(format, text string, typ TimeFormatType) (*time.Time, error) {
	return ParseTimeFormatIn(format, text, typ, time.UTC, nil)
}

// ParseTimeFormatIn parses a text by a format, as a civil time in a location
// unless the text names a time zone, which loadLocation looks up.
func ParseTimeFormatIn(
	format, text string,
	typ TimeFormatType,
	location *time.Location,
	loadLocation func(name string) (*time.Location, error),
) (*time.Time, error) {
	p := &timeParser{text: skipSpace(text), typ: typ, location: location, loadLocation: loadLocation}
	p.setDefaults()
	if err := p.parse(format); err != nil {
		return nil, fmt.Errorf("error parsing [%s] with format [%s]: %w", text, format, err)
	}
	if skipSpace(p.text) != "" {
		return nil, fmt.Errorf("error parsing [%s] with format [%s]: found unparsed text [%s]", text, format, p.text)
	}
	t, err := p.result()
	if err != nil {
		return nil, fmt.Errorf("error parsing [%s] with format [%s]: %w", text, format, err)
	}
	return &t, nil
}

func skipSpace(s string) string {
	return strings.TrimLeftFunc(s, unicode.IsSpace)
}

// dateForm says which elements give the date: those of the last form in the
// format do.
type dateForm int

const (
	monthAndDay dateForm = iota
	dayOfYear
	weekOfYear
	isoDate
)

type timeParser struct {
	text         string
	typ          TimeFormatType
	location     *time.Location
	loadLocation func(name string) (*time.Location, error)

	form                     dateForm
	year, century, yearOf100 int // -1 when not given
	month, day, yearDay      int
	week                     int
	firstWeekday             time.Weekday
	weekday                  int // -1 when not given, 0 for Sunday
	isoYear, isoWeek         int // -1 when not given
	isoYearDay               int // -1 when not given

	hour, minute, second, nanosecond int
	is12Hour, isAfternoon            bool
	unixSeconds                      *int64
}

func (p *timeParser) setDefaults() {
	p.year, p.century, p.yearOf100 = -1, -1, -1
	p.month, p.day, p.yearDay = 1, 1, 1
	p.weekday, p.isoYear, p.isoWeek, p.isoYearDay = -1, -1, -1, -1
}

func (p *timeParser) parse(format string) error {
	for format != "" {
		r, size := utf8.DecodeRuneInString(format)
		switch {
		case unicode.IsSpace(r):
			p.text = skipSpace(p.text)
			format = format[size:]
		case r != '%':
			if !strings.HasPrefix(p.text, format[:size]) {
				return fmt.Errorf("mismatch between format character %q and the text [%s]", r, p.text)
			}
			p.text = p.text[size:]
			format = format[size:]
		default:
			length, err := p.element(format[1:])
			if err != nil {
				return err
			}
			format = format[1+length:]
		}
	}
	return nil
}

func (p *timeParser) element(s string) (int, error) {
	if digits, length, ok := secondsElement(s); ok {
		return length, p.seconds(digits)
	}
	switch {
	case s == "":
		return 0, fmt.Errorf("invalid time format")
	case strings.HasPrefix(s, "E4Y"):
		if !p.typ.hasElement('Y') {
			return 0, fmt.Errorf("invalid format: %%E4Y is not allowed for the %s type", p.typ)
		}
		if leadingDigits(p.text, 4) != 4 {
			return 0, fmt.Errorf("could not parse year")
		}
		return 3, p.part('Y', 4)
	case strings.HasPrefix(s, "Ez"):
		if !p.typ.hasElement('z') {
			return 0, fmt.Errorf("invalid format: %%Ez is not allowed for the %s type", p.typ)
		}
		return 2, p.zoneOffset(true)
	}
	element := s[0]
	if element == '%' {
		if !strings.HasPrefix(p.text, "%") {
			return 0, fmt.Errorf("mismatch between format character %q and the text [%s]", element, p.text)
		}
		p.text = p.text[1:]
		return 1, nil
	}
	if element == 'n' || element == 't' {
		p.text = skipSpace(p.text)
		return 1, nil
	}
	if !p.typ.hasElement(element) {
		if FormatTypeTimestamp.hasElement(element) || FormatTypeTime.hasElement(element) {
			return 0, fmt.Errorf("invalid format: %%%c is not allowed for the %s type", element, p.typ)
		}
		return 0, fmt.Errorf("unexpected format type %%%c", element)
	}
	if composite, ok := compositeElements[element]; ok {
		return 1, p.parse(composite)
	}
	return 1, p.part(element, 5)
}

func leadingDigits(s string, limit int) int {
	n := 0
	for n < len(s) && n < limit && '0' <= s[n] && s[n] <= '9' {
		n++
	}
	return n
}

// number reads up to a number of digits, and stops before a digit that would
// exceed the largest value.
func (p *timeParser) number(name string, digits, least, most int) (int, error) {
	limit := leadingDigits(p.text, digits)
	if limit == 0 {
		return 0, fmt.Errorf("could not parse %s: leading character is not a digit", name)
	}
	n, v := 0, 0
	for n < limit && v*10+int(p.text[n]-'0') <= most {
		v = v*10 + int(p.text[n]-'0')
		n++
	}
	if n == 0 || v < least {
		return 0, fmt.Errorf("could not parse %s: [%s] is not between %d and %d", name, p.text[:limit], least, most)
	}
	p.text = p.text[n:]
	return v, nil
}

// name reads the name, or the first three letters of it, of one of the values
// from first.
func (p *timeParser) name(what string, count int, name func(i int) string) (int, error) {
	for i := range count {
		full := name(i)
		for _, candidate := range []string{full, full[:3]} {
			if len(p.text) >= len(candidate) && strings.EqualFold(p.text[:len(candidate)], candidate) {
				p.text = p.text[len(candidate):]
				return i, nil
			}
		}
	}
	return 0, fmt.Errorf("unexpected %s [%s]", what, p.text)
}

func (p *timeParser) setForm(form dateForm) {
	if p.form == form {
		return
	}
	p.form = form
	if form != isoDate {
		p.isoYear = -1
	}
	p.month, p.day = 1, 1
}

func (p *timeParser) part(element byte, yearDigits int) (err error) {
	switch element {
	case 'A', 'a':
		p.weekday, err = p.name("day of week", 7, func(i int) string { return time.Weekday(i).String() })
	case 'B', 'b', 'h':
		var month int
		if month, err = p.name("month", 12, func(i int) string { return time.Month(i + 1).String() }); err == nil {
			p.setForm(monthAndDay)
			p.month = month + 1
		}
	case 'C':
		p.year = -1
		p.century, err = p.number("century", 2, 0, 99)
	case 'd', 'e':
		p.text = skipSpace(p.text)
		p.setForm(monthAndDay)
		p.day, err = p.number("day number", 2, 1, 31)
	case 'G':
		p.setForm(isoDate)
		p.isoYear, err = p.number("year", 5, 0, 10000)
	case 'g':
		p.setForm(isoDate)
		if p.isoYear, err = p.number("year", 2, 0, 99); err == nil {
			p.isoYear = fullYear(p.isoYear)
		}
	case 'H', 'k':
		p.text = skipSpace(p.text)
		p.is12Hour = false
		p.hour, err = p.number("hour number", 2, 0, 23)
	case 'I', 'l':
		p.text = skipSpace(p.text)
		p.is12Hour = true
		p.hour, err = p.number("hour number", 2, 1, 12)
	case 'J':
		p.isoWeek = -1
		p.isoYearDay, err = p.number("day of year number", 3, 1, 371)
	case 'j':
		p.setForm(dayOfYear)
		p.yearDay, err = p.number("day of year number", 3, 1, 366)
	case 'M':
		p.minute, err = p.number("minute number", 2, 0, 59)
	case 'm':
		p.setForm(monthAndDay)
		p.month, err = p.number("month", 2, 1, 12)
	case 'P', 'p':
		return p.noon()
	case 'Q':
		var quarter int
		if quarter, err = p.number("quarter", 1, 1, 4); err == nil {
			p.setForm(monthAndDay)
			p.month, p.day = quarter*3-2, 1
		}
	case 'S':
		p.second, err = p.number("second number", 2, 0, 60)
		p.nanosecond = 0
	case 's':
		return p.unix()
	case 'U', 'W':
		p.setForm(weekOfYear)
		p.firstWeekday = time.Sunday
		if element == 'W' {
			p.firstWeekday = time.Monday
		}
		p.week, err = p.number("week", 2, 0, 53)
	case 'u':
		if p.weekday, err = p.number("day of week", 1, 1, 7); err == nil {
			p.weekday %= 7
		}
	case 'V':
		p.isoYearDay = -1
		p.isoWeek, err = p.number("week", 2, 1, 53)
	case 'w':
		p.weekday, err = p.number("day of week", 1, 0, 6)
	case 'Y':
		p.century, p.yearOf100 = -1, -1
		if p.form == isoDate {
			p.setForm(monthAndDay)
		}
		p.year, err = p.number("year", yearDigits, 0, 10000)
	case 'y':
		p.year = -1
		p.yearOf100, err = p.number("year", 2, 0, 99)
	case 'Z':
		return p.zone()
	case 'z':
		return p.zoneOffset(false)
	}
	return err
}

// fullYear returns the year that two digits stand for.
func fullYear(yearOf100 int) int {
	if yearOf100 < 69 {
		return 2000 + yearOf100
	}
	return 1900 + yearOf100
}

func (p *timeParser) noon() error {
	if len(p.text) >= 2 {
		switch strings.ToLower(p.text[:2]) {
		case "am":
			p.isAfternoon = false
			p.text = p.text[2:]
			return nil
		case "pm":
			p.isAfternoon = true
			p.text = p.text[2:]
			return nil
		}
	}
	return fmt.Errorf("unexpected text [%s] for AM or PM", p.text)
}

// seconds reads seconds with up to a number of digits after the decimal
// point, or with any number of them.
func (p *timeParser) seconds(digits int) error {
	if !p.typ.hasElement('S') {
		return fmt.Errorf("invalid format: %%S is not allowed for the %s type", p.typ)
	}
	if err := p.part('S', 0); err != nil {
		return err
	}
	if !strings.HasPrefix(p.text, ".") {
		return nil
	}
	limit := digits
	if digits < 0 {
		limit = len(p.text)
	}
	n := leadingDigits(p.text[1:], limit)
	if n == 0 {
		return nil
	}
	if leadingDigits(p.text[1+n:], 1) > 0 {
		return fmt.Errorf("found more than %d fractional second digits", digits)
	}
	fraction := (p.text[1:1+n] + "000000000")[:9]
	nanosecond, err := strconv.Atoi(fraction)
	if err != nil {
		return err
	}
	p.nanosecond = nanosecond / 1000 * 1000
	p.text = p.text[1+n:]
	return nil
}

func (p *timeParser) unix() error {
	n := 0
	if strings.HasPrefix(p.text, "-") {
		n = 1
	}
	n += leadingDigits(p.text[n:], len(p.text))
	seconds, err := strconv.ParseInt(p.text[:n], 10, 64)
	if err != nil {
		return fmt.Errorf("could not parse unix seconds: %w", err)
	}
	p.unixSeconds = &seconds
	p.text = p.text[n:]
	return nil
}

// zone reads the name of a time zone.
func (p *timeParser) zone() error {
	n := strings.IndexFunc(p.text, unicode.IsSpace)
	if n < 0 {
		n = len(p.text)
	}
	name := p.text[:n]
	load := p.loadLocation
	if load == nil || name == "" || name == "Z" {
		return fmt.Errorf("invalid time zone: %s", name)
	}
	location, err := load(name)
	if err != nil {
		return fmt.Errorf("invalid time zone: %s", name)
	}
	p.location = location
	p.text = p.text[n:]
	return nil
}

// zoneOffset reads an offset from UTC such as +0530. An RFC 3339 one may also
// be Z, or have a colon.
func (p *timeParser) zoneOffset(isRFC3339 bool) error {
	if isRFC3339 && strings.HasPrefix(p.text, "Z") {
		p.location = time.UTC
		p.text = p.text[1:]
		return nil
	}
	s := p.text
	if s == "" || (s[0] != '+' && s[0] != '-') {
		return fmt.Errorf("unexpected offset format [%s]", s)
	}
	sign := 1
	if s[0] == '-' {
		sign = -1
	}
	s = s[1:]
	if leadingDigits(s, 2) != 2 {
		return fmt.Errorf("unexpected offset format [%s]", p.text)
	}
	hours, _ := strconv.Atoi(s[:2])
	s = s[2:]
	minutes := 0
	digits := s
	if isRFC3339 {
		digits = strings.TrimPrefix(s, ":")
	}
	if leadingDigits(digits, 2) == 2 {
		minutes, _ = strconv.Atoi(digits[:2])
		s = digits[2:]
	}
	seconds := hours*3600 + minutes*60
	if seconds > 14*3600 || minutes > 59 {
		return fmt.Errorf("time zone offset out of range: %s", p.text)
	}
	p.location = time.FixedZone("", sign*seconds)
	p.text = s
	return nil
}

func (p *timeParser) result() (time.Time, error) {
	if p.unixSeconds != nil {
		return time.Unix(*p.unixSeconds, 0).UTC(), nil
	}
	date, err := p.date()
	if err != nil {
		return time.Time{}, err
	}
	hour := p.hour
	if p.is12Hour {
		hour %= 12
		if p.isAfternoon {
			hour += 12
		}
	}
	civil := time.Date(date.Year(), date.Month(), date.Day(), hour, p.minute, p.second, p.nanosecond, time.UTC)
	return value.CivilTimeIn(civil, p.location), nil
}

func (p *timeParser) date() (time.Time, error) {
	year := 1970
	switch {
	case p.year >= 0:
		year = p.year
	case p.century >= 0:
		year = p.century*100 + max(p.yearOf100, 0)
	case p.yearOf100 >= 0:
		year = fullYear(p.yearOf100)
	}
	if p.form == isoDate && p.isoYear >= 0 {
		year = p.isoYear
	}
	if year < 1 || year > 9999 {
		return time.Time{}, fmt.Errorf("invalid year %d", year)
	}
	newYear := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	daysInYear := newYear.AddDate(1, 0, -1).YearDay()
	switch p.form {
	case dayOfYear:
		if p.yearDay > daysInYear {
			return time.Time{}, fmt.Errorf("year %d has %d days, but the specified day of year was %d", year, daysInYear, p.yearDay)
		}
		return newYear.AddDate(0, 0, p.yearDay-1), nil
	case weekOfYear:
		if p.week > WeekOfYear(newYear.AddDate(1, 0, -1), p.firstWeekday) {
			return time.Time{}, fmt.Errorf("week number %d is invalid for year %d", p.week, year)
		}
		firstWeek := newYear.AddDate(0, 0, (int(p.firstWeekday)-int(newYear.Weekday())+7)%7)
		weekday := 0
		if p.weekday >= 0 {
			weekday = (p.weekday - int(p.firstWeekday) + 7) % 7
		}
		return firstWeek.AddDate(0, 0, (p.week-1)*7+weekday), nil
	case isoDate:
		start := ISOYearStart(year)
		length := int(ISOYearStart(year+1).Sub(start) / (24 * time.Hour))
		if p.isoYearDay >= 0 {
			if p.isoYearDay > length {
				return time.Time{}, fmt.Errorf("invalid ISO day of year %d specified for ISO year %d", p.isoYearDay, year)
			}
			return start.AddDate(0, 0, p.isoYearDay-1), nil
		}
		week := max(p.isoWeek, 1)
		if week*7 > length {
			return time.Time{}, fmt.Errorf("invalid ISO week %d specified for ISO year %d", week, year)
		}
		weekday := 0
		if p.weekday >= 0 {
			weekday = (p.weekday + 6) % 7
		}
		return start.AddDate(0, 0, (week-1)*7+weekday), nil
	}
	date := time.Date(year, time.Month(p.month), p.day, 0, 0, 0, 0, time.UTC)
	if date.Day() != p.day {
		return time.Time{}, fmt.Errorf("out-of-range day %d", p.day)
	}
	return date, nil
}
