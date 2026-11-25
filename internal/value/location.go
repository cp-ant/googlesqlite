package value

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	timeZoneOffsetPattern = regexp.MustCompile(`^(?:UTC)?([-+])(\d{1,2})(?::?(\d{1,2}))?$`)
	locationCacheMap      = map[string]*time.Location{}
	locationCacheMu       sync.RWMutex
)

func getCachedLocation(timeZone string) *time.Location {
	locationCacheMu.RLock()
	defer locationCacheMu.RUnlock()
	if loc, exists := locationCacheMap[timeZone]; exists {
		return loc
	}
	return nil
}

func setLocationCache(key string, loc *time.Location) {
	locationCacheMu.Lock()
	locationCacheMap[key] = loc
	locationCacheMu.Unlock()
}

func toLocation(timeZone string) (*time.Location, error) {
	if loc := getCachedLocation(timeZone); loc != nil {
		return loc, nil
	}
	loc, err := loadLocation(timeZone)
	if err != nil {
		return nil, fmt.Errorf("failed to load location from %s: %w", timeZone, err)
	}
	setLocationCache(timeZone, loc)
	return loc, nil
}

func loadLocation(timeZone string) (*time.Location, error) {
	m := timeZoneOffsetPattern.FindStringSubmatch(timeZone)
	if m == nil {
		return time.LoadLocation(timeZone)
	}
	hour, minute := atoi(m[2]), atoi(m[3])
	if hour > 14 || minute > 59 {
		return nil, fmt.Errorf("the offset is out of range")
	}
	offset := hour*60*60 + minute*60
	if m[1] == "-" {
		offset = -offset
	}
	return time.FixedZone("UTC"+strings.TrimPrefix(timeZone, "UTC"), offset), nil
}

func modifyTimeZone(t time.Time, loc *time.Location) (time.Time, error) {
	// remove timezone parameter from time
	format := t.Format("2006-01-02T15:04:05.999999999")
	return parseTimestamp(format, loc)
}
func timeFromUnixNano(unixNano int64) time.Time {
	return time.Unix(0, unixNano)
}
