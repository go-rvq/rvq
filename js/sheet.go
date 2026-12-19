package js

import (
	"embed"
	"io/fs"
)

//go:embed sheet/dist
var sheetFiles embed.FS

// Sheet are the files of the Sheets' calculation in the browser
// (sheet/dist, built by sheet/build.sh): sheet.wasm.gz (Excel's style),
// sheetgad.wasm.gz (with gad's) and Go's wasm_exec.js — served by the vendor,
// the wasm gzip.
func Sheet() fs.FS {
	sub, err := fs.Sub(sheetFiles, "sheet/dist")
	if err != nil {
		panic(err)
	}
	return sub
}
