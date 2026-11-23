package value

// Truth is a three-valued logic result.
type Truth int

const (
	Unknown Truth = iota
	False
	True
)

func truthOf(cond bool) Truth {
	if cond {
		return True
	}
	return False
}

// Equal compares a and b under SQL equality, where a NULL operand makes the
// result Unknown. Structs compare field by field: one pair of unequal fields
// makes them unequal whatever the other fields hold, and otherwise one NULL
// field makes the result Unknown.
//
// Value.EQ answers a different question: grouping and ordering rely on it
// to treat two NULL fields as the same.
func Equal(a, b Value) (Truth, error) {
	if a == nil || b == nil {
		return Unknown, nil
	}
	sa, ok := a.(*StructValue)
	if !ok {
		cond, err := a.EQ(b)
		return truthOf(cond), err
	}
	sb, err := b.ToStruct()
	if err != nil {
		return Unknown, err
	}
	if len(sa.Values) != len(sb.Values) {
		return False, nil
	}
	result := True
	for i := range sa.Values {
		field, err := Equal(sa.Values[i], sb.Values[i])
		if err != nil {
			return Unknown, err
		}
		switch field {
		case False:
			return False, nil
		case Unknown:
			result = Unknown
		}
	}
	return result, nil
}

// EqualAny reports whether v is equal to any element: False for no elements,
// otherwise True when one is equal, otherwise Unknown when a comparison was.
func EqualAny(v Value, elems []Value) (Truth, error) {
	result := False
	for _, elem := range elems {
		cond, err := Equal(v, elem)
		if err != nil {
			return Unknown, err
		}
		switch cond {
		case True:
			return True, nil
		case Unknown:
			result = Unknown
		}
	}
	return result, nil
}

// ToValue returns the BOOL for t, NULL when it is Unknown.
func (t Truth) ToValue() Value {
	switch t {
	case True:
		return BoolValue(true)
	case False:
		return BoolValue(false)
	}
	return nil
}
