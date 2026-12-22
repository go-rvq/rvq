// Package sources hashes the sources of the wasm of mediaguard: the files of
// x/mediaguard and of its command (no tests), by name — what a build of it
// is made of.
package sources

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Hash is the hash of the sources of x/mediaguard under the root of the
// module rvq (rel: the path of that root from the working directory).
func Hash(rel string) (string, error) {
	root := filepath.Join(rel, "..", "x", "mediaguard")
	var names []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			names = append(names, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			return "", err
		}
		rel, _ := filepath.Rel(root, n)
		h.Write([]byte(filepath.ToSlash(rel) + "\x00"))
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
