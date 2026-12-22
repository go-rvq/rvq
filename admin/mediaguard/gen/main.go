// Command gen builds x/mediaguard for the browser into ../dist: the wasm
// (gzip), the wasm_exec.js of the same Go, the hash of its sources
// (sources.sha256: TestDistCurrent). Run by go generate in admin/mediaguard.
package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/go-rvq/rvq/admin/mediaguard/internal/sources"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dist, err := filepath.Abs("dist")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return err
	}
	raw := filepath.Join(dist, "mediaguard.wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", raw, "github.com/go-rvq/rvq/x/mediaguard/cmd/wasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	data, err := os.ReadFile(raw)
	if err != nil {
		return err
	}
	_ = os.Remove(raw)
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	_, _ = zw.Write(data)
	_ = zw.Close()
	if err := os.WriteFile(raw+".gz", gz.Bytes(), 0o644); err != nil {
		return err
	}
	// the wasm_exec.js of the go that built it (go env GOROOT)
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	execJS, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dist, "wasm_exec.js"), execJS, 0o644); err != nil {
		return err
	}
	sum, err := sources.Hash("..")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dist, "sources.sha256"), []byte(sum+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("dist/mediaguard.wasm.gz: %d bytes (%d unpacked)\n", gz.Len(), len(data))
	return nil
}
