//go:build js && wasm

// Package bridge puts the calculation of sheetjs on the page:
// window.RvqSheet, its styles, and the event "rvq-sheet-ready".
package bridge

import (
	"syscall/js"

	"github.com/go-rvq/rvq/x/sheet/sheetjs"
)

// Serve defines window.RvqSheet (its styles) and waits, the page calling it.
func Serve(styles ...string) {
	obj := js.Global().Get("Object").New()
	ss := js.Global().Get("Array").New()
	for _, s := range styles {
		ss.Call("push", s)
	}
	obj.Set("styles", ss)
	obj.Set("evaluate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return `{"error":"sheet: evaluate(json)"}`
		}
		return string(sheetjs.Evaluate([]byte(args[0].String())))
	}))
	obj.Set("rewrite", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 4 {
			return js.Null()
		}
		return sheetjs.Rewrite(args[0].String(), args[1].String(), args[2].Int(), args[3].Int())
	}))
	obj.Set("renameColumn", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 3 {
			return js.Null()
		}
		return sheetjs.RenameColumn(args[0].String(), args[1].String(), args[2].String())
	}))
	js.Global().Set("RvqSheet", obj)
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("rvq-sheet-ready"))
	select {}
}
