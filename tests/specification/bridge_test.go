package specification

import (
	"fmt"
	"github.com/multteog/cupbokki/internal/wasm"
	"github.com/multteog/cupbokki/internal/wat"
	"strings"
)

type bridge struct {
	Bytes   []byte
	Results []string
}

// Transfer floats and vectors as integers so JavaScript cannot quiet signaling NaNs.
func bridges(module *wasm.Module) map[string]bridge {
	var types []uint32
	for _, item := range module.Imports {
		if item.Kind == wasm.ExternalFunction {
			types = append(types, item.TypeIndex)
		}
	}
	for _, function := range module.Functions {
		types = append(types, function.TypeIndex)
	}
	result := map[string]bridge{}
	for _, item := range module.Exports {
		if item.Kind != wasm.ExternalFunction {
			continue
		}
		signature := module.Types[types[item.Index]]
		if needsBridge(signature.Parameters) || needsBridge(signature.Results) {
			result[item.Name] = makeBridge(signature)
		}
	}
	return result
}

func needsBridge(types []wasm.ValueType) bool {
	for _, value := range types {
		if value == wasm.F32 || value == wasm.F64 || value == wasm.V128 {
			return true
		}
	}
	return false
}

func makeBridge(signature wasm.FunctionType) bridge {
	var imported, outer, locals, body strings.Builder
	transfer := map[wasm.ValueType]string{wasm.F32: "i32", wasm.F64: "i64", wasm.V128: "i64 i64"}
	declare := func(kind string, value wasm.ValueType) {
		name := value.Name()
		fmt.Fprintf(&imported, " (%s %s)", kind, name)
		if replacement, found := transfer[value]; found {
			name = replacement
		}
		fmt.Fprintf(&outer, " (%s %s)", kind, name)
	}
	slot := 0
	for _, value := range signature.Parameters {
		declare("param", value)
		fmt.Fprintf(&body, " local.get %d", slot)
		slot++
		switch value {
		case wasm.V128:
			fmt.Fprintf(&body, " i64x2.splat local.get %d i64x2.replace_lane 1", slot)
			slot++
		case wasm.F32:
			body.WriteString(" f32.reinterpret_i32")
		case wasm.F64:
			body.WriteString(" f64.reinterpret_i64")
		}
	}
	body.WriteString(" call 0")
	result := bridge{Results: []string{}}
	for index, value := range signature.Results {
		declare("result", value)
		result.Results = append(result.Results, value.Name())
		fmt.Fprintf(&locals, " (local %s)", value.Name())
		fmt.Fprintf(&body, " local.set %d", slot+len(signature.Results)-1-index)
	}
	for index, value := range signature.Results {
		fmt.Fprintf(&body, " local.get %d", slot+index)
		switch value {
		case wasm.V128:
			fmt.Fprintf(&body, " i64x2.extract_lane 0 local.get %d i64x2.extract_lane 1", slot+index)
		case wasm.F32:
			body.WriteString(" i32.reinterpret_f32")
		case wasm.F64:
			body.WriteString(" i64.reinterpret_f64")
		}
	}
	source := fmt.Sprintf(`(module (import "host" "target" (func%s)) (func (export "run")%s%s%s))`, imported.String(), outer.String(), locals.String(), body.String())
	module, messages := wat.Assemble([]byte(source), "bridge", nil)
	if module == nil {
		panic(messages[0].Message)
	}
	result.Bytes = wasm.Encode(module, wasm.EncodeOptions{}, nil)
	return result
}
