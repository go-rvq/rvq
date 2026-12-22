//go:build js && wasm

// Command wasm is mediaguard in the browser: rvqMediaGuardCheck(name, bytes,
// limits) — the name of a file, its bytes (a Uint8Array), the limits as JSON
// ("" the defaults) — answers its report as JSON (mediaguard.Report);
// rvqMediaGuardReady is true once it is there. Built by admin/mediaguard's
// generate (gen).
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/go-rvq/rvq/x/mediaguard"
)

func main() {
	js.Global().Set("rvqMediaGuardCheck", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 2 {
			return `{"problems":[{"code":"invalid"}]}`
		}
		data := make([]byte, args[1].Length())
		js.CopyBytesToGo(data, args[1])
		l := mediaguard.DefaultLimits()
		if len(args) > 2 && args[2].Type() == js.TypeString && args[2].String() != "" {
			_ = json.Unmarshal([]byte(args[2].String()), &l)
		}
		out, _ := json.Marshal(mediaguard.Check(args[0].String(), data, l))
		return string(out)
	}))
	js.Global().Set("rvqMediaGuardReady", true)
	select {}
}
