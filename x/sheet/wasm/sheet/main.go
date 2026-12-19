//go:build js && wasm

// Command sheet is the calculation of a table's formulas in the browser
// (go-rvq/rvq#37): window.RvqSheet — evaluate(json) the JSON of the values
// (sheetjs), rewrite(src, axis, at, count), renameColumn(src, old, new) —,
// Excel's style. Built by js/sheet/build.sh; the table builder loads it on
// demand.
package main

import "github.com/go-rvq/rvq/x/sheet/wasm/internal/bridge"

func main() { bridge.Serve("sheet") }
