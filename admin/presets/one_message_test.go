package presets

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The messages of the server go by ctx.Flash (the portal FlashPortalName): the snackbar of
// the browser (vars.presetsMessage) is written by no Go code but the layouts,
// which draw it, and what is born in the browser.
func TestOneWayOfMessages(t *testing.T) {
	root := filepath.Join("..", "..")
	allowed := []string{
		"admin/presets/presets.go", "admin/presets/presets_layout.go", // the layouts
		"admin/pagebuilder/builder.go", // the editor's
		"admin/media/file_drop.go",     // a file refused as it is dropped
		"admin/presets/flash_messages.go",
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || p != root && strings.HasPrefix(n, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if strings.Contains(string(src), "presetsMessage") && !slices.Contains(allowed, filepath.ToSlash(rel)) {
			t.Errorf("%s writes vars.presetsMessage: a message of the server is ctx.ShowMessage's", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
