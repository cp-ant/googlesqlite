//go:build js

package internal

// This is the js/wasm build of the JavaScript UDF evaluator. It uses goja
// (pure Go) because modernc.org/quickjs — used by the !js build — depends
// on modernc.org/libc, which has no GOOS=js port. goja reaches
// reflect.Value.MethodByName, so the js/wasm binary does not benefit from
// the dead-code-elimination win the native build gets; replacing goja
// here needs a JS engine that builds for js/wasm (e.g. a wasm2go
// transpilation of QuickJS).

import (
	"fmt"

	"github.com/dop251/goja"

	"github.com/goccy/googlesqlite/internal/value"
)

func EVAL_JAVASCRIPT(code string, retType *Type, argNames []string, args []value.Value) (value.Value, error) {
	vm := goja.New()
	for i := range args {
		if err := vm.Set(argNames[i], javaScriptArgument(args[i])); err != nil {
			return nil, fmt.Errorf(
				"failed to set argument variable for %s as %v",
				argNames[i],
				args[i],
			)
		}
	}
	evalCode := fmt.Sprintf(`
function googlesqlite_javascript_func() { %s }
googlesqlite_javascript_func();
`, code)
	ret, err := vm.RunString(evalCode)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate javascript code %s: %w", code, err)
	}
	typ, err := retType.ToGoogleSQLType()
	if err != nil {
		return nil, fmt.Errorf("failed to get return type: %w", err)
	}
	value, err := valueFromJavaScript(typ, ret.Export())
	if err != nil {
		return nil, fmt.Errorf("failed to convert googlesqlite value from %v: %w", ret, err)
	}
	return value, nil
}
