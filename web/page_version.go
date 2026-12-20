package web

import (
	"fmt"
	"os"
	"runtime/debug"
)

// AssetsVersion is the version of the program's assets in their addresses
// (main.js?<it>): the commit of the app (vcs.revision, as its version
// subcommand tells), its first 12 characters; a build with changes not
// committed, the commit and the time of the executable (another build of
// the same commit, another address); no commit known (go run, tests), the
// time of the executable. An app may set its own (SetAssetsVersion: the
// commit and the hash of its binary). Empty, the assets are revalidated at
// each load (PacksHandler).
var AssetsVersion = defaultAssetsVersion()

// SetAssetsVersion sets the version of the assets (v empty: as it is).
func SetAssetsVersion(v string) {
	if v != "" {
		AssetsVersion = v
	}
}

func defaultAssetsVersion() string {
	commit, dirty := "", false
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				commit = s.Value
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
	}
	if len(commit) > 12 {
		commit = commit[:12]
	}
	mtime := ""
	if exe, _ := os.Executable(); exe != "" {
		if s, _ := os.Stat(exe); s != nil {
			mtime = fmt.Sprint(s.ModTime().Unix())
		}
	}
	switch {
	case commit != "" && !dirty:
		return commit
	case commit != "" && mtime != "":
		return commit + "-" + mtime
	case commit != "":
		return commit
	}
	return mtime
}
