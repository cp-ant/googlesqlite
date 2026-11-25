package internal

import (
	"fmt"
	"strings"
	"sync"

	"github.com/goccy/go-googlesql"
	"github.com/goccy/go-json"

	"github.com/goccy/googlesqlite/internal/value"
)

func CAST(expr value.Value, fromType, toType *Type, isSafeCast bool) (value.Value, error) {
	from, err := fromType.ToGoogleSQLType()
	if err != nil {
		return nil, fmt.Errorf("failed to get googlesql type from cast base type: %w", err)
	}
	to, err := toType.ToGoogleSQLType()
	if err != nil {
		return nil, fmt.Errorf("failed to get googlesql type from cast target type: %w", err)
	}
	return castBetween(expr, from, to, isSafeCast)
}

func castBetween(expr value.Value, from, to googlesql.Googlesql_TypeNode, isSafeCast bool) (value.Value, error) {
	fromValue, err := CastValue(from, expr)
	if err != nil {
		if isSafeCast {
			return nil, nil
		}
		return nil, err
	}
	casted, err := CastValue(to, fromValue)
	if err != nil {
		if isSafeCast {
			return nil, nil
		}
		return nil, err
	}
	return casted, nil
}

func bindCast(args ...value.Value) (value.Value, error) {
	if len(args) != 4 {
		return nil, fmt.Errorf("CAST: invalid number of arguments: got %d, want 4", len(args))
	}
	jsonEncodedFromType, err := args[1].ToString()
	if err != nil {
		return nil, err
	}
	jsonEncodedToType, err := args[2].ToString()
	if err != nil {
		return nil, err
	}
	from, err := castType(jsonEncodedFromType)
	if err != nil {
		return nil, fmt.Errorf("failed to get googlesql type from cast base type: %w", err)
	}
	to, err := castType(jsonEncodedToType)
	if err != nil {
		return nil, fmt.Errorf("failed to get googlesql type from cast target type: %w", err)
	}
	isSafeCast, err := args[3].ToBool()
	if err != nil {
		return nil, err
	}
	return castBetween(args[0], from, to, isSafeCast)
}

var castTypes sync.Map // googlesql.Googlesql_TypeNode by JSON text

// castType builds a type once for all the rows that are cast to it.
func castType(jsonEncoded string) (googlesql.Googlesql_TypeNode, error) {
	if typ, ok := castTypes.Load(jsonEncoded); ok {
		return typ.(googlesql.Googlesql_TypeNode), nil
	}
	var decoded Type
	if err := json.Unmarshal([]byte(jsonEncoded), &decoded); err != nil {
		return nil, err
	}
	typ, err := decoded.ToGoogleSQLType()
	if err != nil {
		return nil, err
	}
	// What a PROTO or an ENUM stands for depends on what is registered.
	if typ != nil && !strings.Contains(jsonEncoded, "PROTO") && !strings.Contains(jsonEncoded, "ENUM") {
		castTypes.Store(jsonEncoded, typ)
	}
	return typ, nil
}
