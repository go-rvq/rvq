#!/bin/sh
# The wasm of the Sheets (go-rvq/rvq#37): x/sheet/wasm/sheet (Excel's style)
# and x/sheet/wasm/sheetgad (with gad's), compressed (.wasm.gz: the vendor
# serves them gzip), and Go's wasm_exec.js — into dist/, embedded (js.Sheet)
# and served by the vendor (/_rvq/vendor/sheet/…), loaded on demand by the
# table builder.
set -e
cd "$(dirname "$0")/../.."
out=js/sheet/dist
tmp=${GOTMPDIR:-/tmp}/rvq-sheet-wasm
mkdir -p "$out" "$tmp"
for p in sheet sheetgad; do
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$tmp/$p.wasm" ./x/sheet/wasm/$p
	gzip -9 -n -c "$tmp/$p.wasm" > "$out/$p.wasm.gz"
done
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
rm -rf "$tmp"
ls -la "$out"
