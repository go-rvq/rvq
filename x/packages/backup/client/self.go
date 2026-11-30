package client

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// UpdatedEnv is the variable a client run again after it updated itself
// has: the sum of the binary it became (no update again to the same: a
// binary that still differs is an error, not a loop).
const UpdatedEnv = "BACKUP_CLIENT_UPDATED"

// Updated is what Pull says when the client updated itself to the binary
// of the state (Options.SelfUpdate): Path the program to run again, with
// the same arguments (and UpdatedEnv=Sum).
type Updated struct {
	Path string
	Sum  string
}

func (u *Updated) Error() string {
	return "backup client: updated to the binary of the state (" + u.Path + "): run again"
}

// selfUpdate makes the program running the binary of the state m — the
// "<source>.binary" of its "<source>.platform" (this one's only) —, when it is another: the
// path of the program updated; "" when it is the same, or it cannot be
// (another platform, a state with no binary, a folder not writable: said).
func (p *puller) selfUpdate(ctx context.Context, m *backup.Manifest) (*Updated, error) {
	src, rel := sourceMeta(m, "binary")
	if rel == "" {
		return nil, nil
	}
	if pf, here := m.Header.Meta[src+".platform"], runtime.GOOS+"/"+runtime.GOARCH; pf != here {
		p.o.Log("the binary of the state is of %q, this one of %s: not updated", pf, here)
		return nil, nil
	}
	e, ok := m.Find(rel)
	if !ok || e.Type != backup.TypeFile {
		return nil, nil
	}
	exe := p.o.Executable
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return nil, err
		}
	}
	exe, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(exe)
	if err != nil {
		return nil, err
	}
	if s, err := backup.SumFile(nil, exe, fi); err != nil {
		return nil, err
	} else if s == e.Sum {
		return nil, nil
	}
	if os.Getenv(UpdatedEnv) == e.Sum.String() {
		return nil, errors.New("backup client: updated to the binary of the state, and still another: not again")
	}
	// beside the program: renamed over it (the one running keeps its file)
	part := exe + ".backup-update"
	if _, err := os.Lstat(part); err == nil {
		if err := os.Remove(part); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		p.o.Log("the program cannot be updated (%v): the pull goes on with this one", err)
		return nil, nil
	}
	f.Close()
	os.Remove(part)
	p.o.Log("updating the program to the binary of the state (%s)", rel)
	if _, err := p.downloadTo(ctx, e, part); err != nil {
		os.Remove(part)
		if errors.Is(err, errChanged) {
			p.o.Log("the binary of the state changed on the server: not updated")
			return nil, nil
		}
		return nil, fmt.Errorf("backup client: the binary of the state: %w", err)
	}
	mode := e.Mode.Perm() | 0o100 // runnable by its owner, at least
	if err := os.Chmod(part, mode); err != nil {
		os.Remove(part)
		return nil, err
	}
	if err := os.Rename(part, exe); err != nil {
		os.Remove(part)
		return nil, err
	}
	return &Updated{Path: exe, Sum: e.Sum.String()}, nil
}

// sourceMeta is the meta name of a source of m ("<source>.<name>", the
// first source in order that has it): the source and the value; "" none.
func sourceMeta(m *backup.Manifest, name string) (source, value string) {
	var keys []string
	for k := range m.Header.Meta {
		if strings.HasSuffix(k, "."+name) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return "", ""
	}
	return strings.TrimSuffix(keys[0], "."+name), m.Header.Meta[keys[0]]
}
