//go:build js && wasm

// Command sheetgad is sheet with gad's style too (x/sheet/sheetgad): the
// table builder loads it on demand, for a table of gad's formulas only.
package main

import (
	"github.com/go-rvq/rvq/x/sheet"
	"github.com/go-rvq/rvq/x/sheet/sheetgad"
	"github.com/go-rvq/rvq/x/sheet/sheetjs"
	"github.com/go-rvq/rvq/x/sheet/wasm/internal/bridge"
)

func main() {
	sheetjs.Engines["gad"] = func() sheet.Engine { return sheetgad.New() }
	bridge.Serve("sheet", "gad")
}
