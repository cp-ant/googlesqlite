package date

import (
	"fmt"
	"time"

	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

func LAST_DAY(t time.Time, part string) (value.Value, error) {
	start, err := truncateDate(t, part)
	if err != nil {
		return nil, fmt.Errorf("LAST_DAY: %w", err)
	}
	if _, ok := helper.WeekPartToOffset[part]; ok {
		return value.DateValue(start.AddDate(0, 0, 6)), nil
	}
	switch part {
	case "MONTH":
		return value.DateValue(start.AddDate(0, 1, -1)), nil
	case "QUARTER":
		return value.DateValue(start.AddDate(0, 3, -1)), nil
	case "YEAR":
		return value.DateValue(start.AddDate(1, 0, -1)), nil
	case "ISOYEAR":
		year, _ := t.ISOWeek()
		return value.DateValue(helper.ISOYearStart(year+1).AddDate(0, 0, -1)), nil
	}
	return nil, fmt.Errorf("LAST_DAY: unexpected part %s", part)
}

func BindLastDay(args ...value.Value) (value.Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return nil, fmt.Errorf("LAST_DAY: invalid number of arguments: got %d, want 1 or 2", len(args))
	}
	if helper.ExistsNull(args) {
		return nil, nil
	}
	t, err := args[0].ToTime()
	if err != nil {
		return nil, err
	}
	var part = "MONTH"
	if len(args) == 2 {
		p, err := args[1].ToString()
		if err != nil {
			return nil, err
		}
		part = p
	}
	return LAST_DAY(t, part)
}
