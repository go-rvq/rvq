package backup

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// AppOptions of AppSource.
type AppOptions struct {
	// Binary is the program ("": the one running, os.Executable).
	Binary string
	// Platform is the binary's, GOOS/GOARCH (Binary "": the one running's;
	// else "", unknown: no client updates itself by it).
	Platform string
	// Config are the files of the configuration, of the root — those not
	// there are left out (default: app.yml, app.yaml, .env). The secure
	// key (.secure_key) is never one: the copy makes its own.
	Config []string
}

// AppSource is the source of the application itself: its binary — at its
// path of the root, or "app" when it is out of it — and its configuration.
// Meta: "binary", its path in the state; "signature", the one of its
// signature (<binary>.sig beside it, when it is there: SigSuffix);
// "platform", its GOOS/GOARCH (the client updates itself by it, of its own
// platform only); "config", the files, ",".
func AppSource(o AppOptions) SourceFunc {
	return func(ctx context.Context, st *State) error {
		bin, platform := o.Binary, o.Platform
		if bin == "" {
			var err error
			if bin, err = os.Executable(); err != nil {
				return err
			}
			platform = runtime.GOOS + "/" + runtime.GOARCH
		}
		bin, err := filepath.EvalSymlinks(bin)
		if err != nil {
			return err
		}
		at := "app"
		if rel, err := st.FS.rel(bin); err == nil {
			at = rel
		}
		if err := st.FS.AddFrom(at, bin); err != nil {
			return err
		}
		if err := st.FS.Meta("binary", at); err != nil {
			return err
		}
		// its signature, beside it (SigSuffix): what a client updating itself
		// checks
		if _, err := os.Stat(bin + SigSuffix); err == nil {
			if err := st.FS.AddFrom(at+SigSuffix, bin+SigSuffix); err != nil {
				return err
			}
			if err := st.FS.Meta("signature", at+SigSuffix); err != nil {
				return err
			}
		}
		if platform != "" {
			if err := st.FS.Meta("platform", platform); err != nil {
				return err
			}
		}
		config := o.Config
		if config == nil {
			config = []string{"app.yml", "app.yaml", ".env"}
		}
		var have []string
		for _, c := range config {
			if filepath.Base(c) == ".secure_key" {
				continue
			}
			if err := st.FS.Add(c); err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				return err
			}
			have = append(have, filepath.ToSlash(c))
		}
		return st.FS.Meta("config", strings.Join(have, ","))
	}
}
