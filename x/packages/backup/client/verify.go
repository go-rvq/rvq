package client

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// VerifyOptions are what Verify does.
type VerifyOptions struct {
	// Dest is the directory of the copy (its Dir/ManifestFile: the state it
	// is of).
	Dest string
	// Fast takes the sums of the cache of the client (a file of the same
	// size, time and inode not read again); else every file is read.
	Fast bool
}

// Problem is a path of the copy that is not as its state says.
type Problem struct {
	Path string
	// What: "missing", "differs" (its content), "not a file", "not a
	// folder", "link" (another target), "out of the state", "worktree"
	// (a file of a repository's worktree not as its index), "metadata" (its
	// mode or time only: not an error).
	What string
}

// Verification is what Verify found.
type Verification struct {
	State string
	// Checked are the entries of the state checked; Problems, what is not
	// as it says — the metadata ones apart (Metadata).
	Checked  int
	Problems []Problem
	Metadata []Problem
}

// Verify checks the copy of o.Dest against the manifest of its state: each
// entry there and as it says (a file by its sum, read; a folder; a link to
// its target), nothing else in the folders of the state — the worktree of a
// repository of the state as its index (git) —; its mode and time said
// apart.
func Verify(ctx context.Context, o VerifyOptions) (*Verification, error) {
	root, err := filepath.Abs(o.Dest)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(root, Dir, ManifestFile))
	if err != nil {
		return nil, fmt.Errorf("backup verify: %s is not a copy of a backup (no %s/%s): %w", root, Dir, ManifestFile, err)
	}
	m, err := backup.ReadManifest(f)
	f.Close()
	if err != nil {
		return nil, err
	}
	var cache *backup.FileCache
	if o.Fast {
		cache = backup.OpenFileCache(filepath.Join(root, Dir, "sums.gz"))
	}
	v := &Verification{State: m.Header.ID}
	bad := func(p, what string) { v.Problems = append(v.Problems, Problem{p, what}) }
	inState := map[string]bool{}
	roots := map[string]bool{}
	for _, e := range m.Entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !safePath(e.Path) {
			continue
		}
		for d := e.Path; d != "." && d != "/" && !inState[d]; d = path.Dir(d) {
			inState[d] = true
		}
		roots[strings.SplitN(e.Path, "/", 2)[0]] = true
		v.Checked++
		full := filepath.Join(root, filepath.FromSlash(e.Path))
		fi, err := os.Lstat(full)
		if err != nil {
			bad(e.Path, "missing")
			continue
		}
		switch e.Type {
		case backup.TypeDir:
			if !fi.IsDir() {
				bad(e.Path, "not a folder")
			}
		case backup.TypeLink:
			if t, err := os.Readlink(full); err != nil || t != e.Target {
				bad(e.Path, "link")
			}
		case backup.TypeFile:
			if !fi.Mode().IsRegular() {
				bad(e.Path, "not a file")
				continue
			}
			var s backup.Sum
			if cache != nil {
				s, err = backup.SumFile(cache, full, fi)
			} else {
				s, err = backup.SumFile(nil, full, fi)
			}
			if err != nil || s != e.Sum {
				bad(e.Path, "differs")
				continue
			}
			if fi.Mode().Perm() != e.Mode.Perm() || !fi.ModTime().Equal(e.MTime) {
				v.Metadata = append(v.Metadata, Problem{e.Path, "metadata"})
			}
		}
	}

	// the worktrees: as their index (the files of the state, not committed,
	// apart)
	repos := gitSources(m)
	keep := map[string]bool{}
	for _, g := range repos {
		dir, err := repo(root, g)
		if errors.Is(err, errNoGit) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("backup verify: the repository %s: %w", g.name, err)
		}
		files, err := tracked(ctx, dir, root, g)
		if err != nil {
			return nil, fmt.Errorf("backup verify: the repository %s: %w", g.name, err)
		}
		for f := range withFolders(files) {
			keep[f] = true
		}
		wt := filepath.Join(root, filepath.FromSlash(g.worktree))
		// the index of the client's repository is the server's: its times
		// refreshed here (git reads what differs), then what is not as it
		_, _ = git(ctx, dir, wt, "update-index", "-q", "--refresh")
		out, err := git(ctx, dir, wt, "diff-files", "--name-only", "-z")
		if err != nil {
			return nil, fmt.Errorf("backup verify: the worktree %s: %w", g.worktree, err)
		}
		for _, p := range strings.Split(out, "\x00") {
			rel := path.Join(g.worktree, p)
			if p == "" || inState[rel] {
				continue
			}
			bad(rel, "worktree")
		}
	}

	// nothing else in the folders of the state
	for r := range roots {
		start := filepath.Join(root, r)
		_ = filepath.WalkDir(start, func(full string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, full)
			rel = filepath.ToSlash(rel)
			if inState[rel] || keep[rel] {
				return nil
			}
			bad(rel, "out of the state")
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		})
	}
	sort.Slice(v.Problems, func(i, j int) bool { return v.Problems[i].Path < v.Problems[j].Path })
	return v, nil
}

// RunVerify is the command `backup verify` (args its flags): the copy
// against its state; an error when it is not as the state says.
func RunVerify(ctx context.Context, name string, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet(name+" backup verify", flag.ContinueOnError)
	fs.SetOutput(errOut)
	dest := fs.String("dest", ".", "the directory of the copy")
	fast := fs.Bool("fast", false, "take the sums of the cache of the client (a file of the same size, time and inode not read again)")
	meta := fs.Bool("metadata", false, "say also the files of another mode or time")
	fs.Usage = func() {
		fmt.Fprintf(errOut, "usage: %s backup verify [flags]\n\n"+
			"Checks the copy against the manifest of its state (%s/%s): every file read.\n\n", name, Dir, ManifestFile)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	v, err := Verify(ctx, VerifyOptions{Dest: *dest, Fast: *fast})
	if err != nil {
		return err
	}
	for _, p := range v.Problems {
		fmt.Fprintf(out, "%s: %s\n", p.What, p.Path)
	}
	if *meta {
		for _, p := range v.Metadata {
			fmt.Fprintf(out, "%s: %s\n", p.What, p.Path)
		}
	}
	fmt.Fprintf(out, "state %s: %d entries checked, %d not as the state, %d of another mode or time\n",
		v.State, v.Checked, len(v.Problems), len(v.Metadata))
	if len(v.Problems) > 0 {
		return fmt.Errorf("the copy is not as its state: %d", len(v.Problems))
	}
	return nil
}
