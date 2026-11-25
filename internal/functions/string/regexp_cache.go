package string

import (
	"regexp"
	"sync"
)

// maxCachedRegexps bounds the cache: a pattern can come from a column.
const maxCachedRegexps = 1000

var regexpCache = struct {
	sync.RWMutex
	compiled map[string]*regexp.Regexp
}{compiled: map[string]*regexp.Regexp{}}

// compileRegexp compiles a pattern once for all the rows that it is used on.
func compileRegexp(expr string) (*regexp.Regexp, error) {
	regexpCache.RLock()
	re, ok := regexpCache.compiled[expr]
	regexpCache.RUnlock()
	if ok {
		return re, nil
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, err
	}
	regexpCache.Lock()
	defer regexpCache.Unlock()
	if len(regexpCache.compiled) >= maxCachedRegexps {
		clear(regexpCache.compiled)
	}
	regexpCache.compiled[expr] = re
	return re, nil
}
