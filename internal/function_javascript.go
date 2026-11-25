//go:build !js

package internal

import (
	"encoding/json"
	"fmt"
	"strings"

	"modernc.org/quickjs"

	"github.com/goccy/googlesqlite/internal/value"
)

// EVAL_JAVASCRIPT runs a JavaScript UDF body with the given arguments and
// converts the result to the declared return type.
//
// The JS engine is modernc.org/quickjs — a pure-Go ccgo transpilation of
// QuickJS. It is used here instead of a reflection-based engine (goja)
// on purpose: goja reaches reflect.Value.MethodByName, which flips the Go
// linker into conservative dead-code mode and retains every method of
// every interface-converted type (tens of MB of unused go-googlesql
// accessors). quickjs does not, so the linker can prune normally.
func EVAL_JAVASCRIPT(code string, retType *Type, argNames []string, args []value.Value) (value.Value, error) {
	vm, err := quickjs.NewVM()
	if err != nil {
		return nil, fmt.Errorf("failed to create javascript VM: %w", err)
	}
	defer vm.Close()

	// Bind each argument as a global. The values are injected as JSON
	// literals — JSON is a subset of JavaScript — which avoids exposing
	// Go objects to the engine via reflection.
	var prelude strings.Builder
	for i := range args {
		enc, err := json.Marshal(javaScriptArgument(args[i]))
		if err != nil {
			return nil, fmt.Errorf("failed to encode argument %s as %v: %w", argNames[i], args[i], err)
		}
		fmt.Fprintf(&prelude, "var %s = %s;\n", argNames[i], enc)
	}
	evalCode := prelude.String() + fmt.Sprintf(
		"function googlesqlite_javascript_func() { %s }\ngooglesqlite_javascript_func();",
		code,
	)
	ret, err := vm.Eval(evalCode, quickjs.EvalGlobal)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate javascript code %s: %w", code, err)
	}
	typ, err := retType.ToGoogleSQLType()
	if err != nil {
		return nil, fmt.Errorf("failed to get return type: %w", err)
	}
	exported, err := jsExport(ret)
	if err != nil {
		return nil, fmt.Errorf("failed to export javascript result: %w", err)
	}
	v, err := valueFromJavaScript(typ, exported)
	if err != nil {
		return nil, fmt.Errorf("failed to convert googlesqlite value from %v: %w", ret, err)
	}
	return v, nil
}

// jsExport converts the result of VM.Eval (nil / string / int / bool /
// float64 / *big.Int / *quickjs.Object / quickjs.Undefined) to its natural
// Go shape: []any for arrays and map[string]any for objects, via JSON.
func jsExport(v any) (any, error) {
	if _, ok := v.(quickjs.Undefined); ok {
		return nil, nil
	}
	obj, ok := v.(*quickjs.Object)
	if !ok {
		return v, nil
	}
	raw, err := obj.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
