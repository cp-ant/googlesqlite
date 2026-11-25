package value

import "sync"

// maxSharedBytes bounds the encoded text that the cache of decoded values
// holds.
const maxSharedBytes = 32 << 20

var shared = struct {
	sync.Mutex
	values map[string]Value
	bytes  int
}{values: map[string]Value{}}

// DecodeShared is DecodeValue for a caller that only reads the value. It
// decodes a STRUCT or an ARRAY once for all the calls that read it, such as
// one for each field or element.
func DecodeShared(v any) (Value, error) {
	s, ok := v.(string)
	if !ok {
		return DecodeValue(v)
	}
	shared.Lock()
	cached, ok := shared.values[s]
	shared.Unlock()
	if ok {
		return cached, nil
	}
	decoded, err := DecodeValue(v)
	if err != nil {
		return nil, err
	}
	switch decoded.(type) {
	case *StructValue, *ArrayValue:
	default:
		return decoded, nil
	}
	shared.Lock()
	defer shared.Unlock()
	if shared.bytes += len(s); shared.bytes > maxSharedBytes {
		clear(shared.values)
		shared.bytes = len(s)
	}
	shared.values[s] = decoded
	return decoded, nil
}

// ConvertSharedArgs is ConvertArgs for a caller that only reads the values.
func ConvertSharedArgs(args ...any) ([]Value, error) {
	values := make([]Value, 0, len(args))
	for _, arg := range args {
		v, err := DecodeShared(arg)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, nil
}
