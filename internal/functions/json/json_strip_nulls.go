package json

import (
	"github.com/goccy/googlesqlite/internal/functions/helper"
	"github.com/goccy/googlesqlite/internal/value"
)

type nullStripper struct {
	includeArrays bool
	removeEmpty   bool
}

// JSON_STRIP_NULLS removes JSON nulls from objects and, with includeArrays,
// from arrays, recursively. removeEmpty also removes what that leaves empty.
func JSON_STRIP_NULLS(v, path string, includeArrays, removeEmpty bool) (value.Value, error) {
	node, err := decodeJSON(v)
	if err != nil {
		return nil, err
	}
	segs, err := parseJSONPath(path)
	if err != nil {
		return nil, err
	}
	s := nullStripper{includeArrays: includeArrays, removeEmpty: removeEmpty}
	return encodeJSON(s.stripAt(node, segs))
}

// stripAt strips the part of node that segs names.
func (s nullStripper) stripAt(node any, segs []pathSegment) any {
	if len(segs) == 0 {
		stripped, _ := s.strip(node)
		return stripped
	}
	switch v := node.(type) {
	case map[string]any:
		if child, ok := v[segs[0].name]; ok && !segs[0].arrayIndex {
			v[segs[0].name] = s.stripAt(child, segs[1:])
		}
	case []any:
		if i := segs[0].index; segs[0].arrayIndex && i >= 0 && i < len(v) {
			v[i] = s.stripAt(v[i], segs[1:])
		}
	}
	return node
}

// strip returns what is left of node, and whether that is nothing. Nothing is
// a JSON null at the root.
func (s nullStripper) strip(node any) (stripped any, drop bool) {
	switch v := node.(type) {
	case nil:
		return nil, true
	case map[string]any:
		for key, child := range v {
			stripped, drop := s.strip(child)
			if drop {
				delete(v, key)
				continue
			}
			v[key] = stripped
		}
		if s.removeEmpty && len(v) == 0 {
			return nil, true
		}
	case []any:
		kept := make([]any, 0, len(v))
		for _, child := range v {
			stripped, drop := s.strip(child)
			if drop && s.includeArrays {
				continue
			}
			kept = append(kept, stripped)
		}
		if s.removeEmpty && s.includeArrays && len(kept) == 0 {
			return nil, true
		}
		return kept, false
	}
	return node, false
}

// BindJsonStripNulls takes the JSON value and then the path, include_arrays
// and remove_empty, each of which may be left out.
func BindJsonStripNulls(args ...value.Value) (value.Value, error) {
	if args[0] == nil || helper.ExistsNull(args) {
		return args[0], nil
	}
	v, err := args[0].ToString()
	if err != nil {
		return nil, err
	}
	path := "$"
	flags := []bool{true, false}
	n := 0
	for _, arg := range args[1:] {
		switch arg := arg.(type) {
		case value.StringValue:
			path = string(arg)
		default:
			b, err := arg.ToBool()
			if err != nil {
				return nil, err
			}
			if n < len(flags) {
				flags[n] = b
			}
			n++
		}
	}
	return JSON_STRIP_NULLS(v, path, flags[0], flags[1])
}
