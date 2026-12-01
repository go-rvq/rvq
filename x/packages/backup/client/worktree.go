package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// A repository of the state (gitedit's BackupSource): its git directory
// ("<source>.git") and the files of its worktree not committed come in the
// state; the client checks the rest of the worktree ("<source>.worktree")
// out of it.
//
// Never by the git directory as it came: its config, its hooks, its
// attributes of the repository are the server's — a filter, a hook, an
// fsmonitor of them would run here. The client checks out by a repository
// of its own, in Dir/git/<source>: the objects of the state's (alternates),
// its HEAD, its refs, its index — a config of nothing but its format.
type gitSource struct {
	name, gitDir, worktree string
}

// gitSources are the repositories of the state of m.
func gitSources(m *backup.Manifest) (out []gitSource) {
	for k, v := range m.Header.Meta {
		name, ok := strings.CutSuffix(k, ".git")
		if !ok || name == "" || strings.ContainsAny(name, `/\.`) {
			continue
		}
		wt := m.Header.Meta[name+".worktree"]
		if !safePath(v) || !safePath(wt) || v != path.Join(wt, ".git") {
			continue
		}
		out = append(out, gitSource{name: name, gitDir: v, worktree: wt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return
}

// in says rel is in the worktree of g — not in its git directory (which is
// the state's).
func (g gitSource) in(rel string) bool {
	return strings.HasPrefix(rel, g.worktree+"/") && rel != g.gitDir && !strings.HasPrefix(rel, g.gitDir+"/")
}

// errNoGit is git not here: the worktree not checked out.
var errNoGit = errors.New("git not found")

// repo is the repository of the client for g, made again from the git
// directory of the copy (Dir/git/<source>).
func repo(root string, g gitSource) (string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", errNoGit
	}
	// the worktree, the git directory and its objects: real folders of the
	// copy, no link on the way (git writes the worktree: never out of it)
	for _, rel := range []string{g.worktree, g.gitDir, g.gitDir + "/objects"} {
		if err := realDir(root, rel); err != nil {
			return "", err
		}
	}
	src := filepath.Join(root, filepath.FromSlash(g.gitDir))
	dir := filepath.Join(root, Dir, "git", g.name)
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(dir, "objects", "info"), 0o700); err != nil {
		return "", err
	}
	// the objects: the state's, read where they are
	if err := os.WriteFile(filepath.Join(dir, "objects", "info", "alternates"), []byte(filepath.Join(src, "objects")+"\n"), 0o600); err != nil {
		return "", err
	}
	// what says which commit and which files: HEAD, the refs, the index
	for _, n := range []string{"HEAD", "packed-refs", "index"} {
		if err := copyPlain(filepath.Join(src, n), filepath.Join(dir, n)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	if shared, _ := filepath.Glob(filepath.Join(src, "sharedindex.*")); len(shared) > 0 {
		for _, s := range shared {
			if err := copyPlain(s, filepath.Join(dir, filepath.Base(s))); err != nil {
				return "", err
			}
		}
	}
	if err := copyRefs(filepath.Join(src, "refs"), filepath.Join(dir, "refs")); err != nil {
		return "", err
	}
	// the config: its format only (read as a file: nothing of it runs)
	config := "[core]\n\trepositoryformatversion = 0\n\tbare = false\n"
	if f, err := git(context.Background(), "", "", "config", "--file", filepath.Join(src, "config"), "--get", "extensions.objectformat"); err == nil {
		if f = strings.TrimSpace(f); f == "sha256" || f == "sha1" {
			config = "[core]\n\trepositoryformatversion = 1\n\tbare = false\n[extensions]\n\tobjectformat = " + f + "\n"
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "config"), []byte(config), 0o600); err != nil {
		return "", err
	}
	return dir, nil
}

// realDir says rel is a folder of root, each part of its way a real
// folder (no link, no file): nil, or ErrNotSafe.
func realDir(root, rel string) error {
	if !safePath(rel) {
		return fmt.Errorf("%w: %q", ErrNotSafe, rel)
	}
	cur := root
	for _, s := range strings.Split(rel, "/") {
		cur = filepath.Join(cur, s)
		fi, err := os.Lstat(cur)
		switch {
		case err != nil:
			return fmt.Errorf("%s: not a folder here", rel)
		case fi.Mode()&fs.ModeSymlink != 0:
			return fmt.Errorf("%w: a link on the way of %s (%s)", ErrNotSafe, rel, cur)
		case !fi.IsDir():
			return fmt.Errorf("%w: a file on the way of %s (%s)", ErrNotSafe, rel, cur)
		}
	}
	return nil
}

// copyPlain copies the file src (a file, never through a link) to dst.
func copyPlain(src, dst string) error {
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s: not a file", src)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o600)
}

// copyRefs copies the refs (files) of src to dst; no link followed.
func copyRefs(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(to, 0o700)
		case d.Type().IsRegular():
			return copyPlain(p, to)
		}
		return nil
	})
}

// gitIn runs git in the repository of the client dir (none: no repository),
// the worktree wt — no config but its own (none of the system's, of the
// user's), no prompt —, stdin given to it: what it says.
func gitIn(ctx context.Context, dir, wt string, stdin []byte, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	env := []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0"}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GIT_") {
			env = append(env, e)
		}
	}
	if dir != "" {
		env = append(env, "GIT_DIR="+dir)
	}
	if wt != "" {
		env = append(env, "GIT_WORK_TREE="+wt)
		cmd.Dir = wt
	}
	cmd.Env = env
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}

// git is gitIn with no stdin.
func git(ctx context.Context, dir, wt string, args ...string) (string, error) {
	return gitIn(ctx, dir, wt, nil, args...)
}

// tracked are the files of the index of the repository dir, as paths of
// the copy (under the worktree of g).
func tracked(ctx context.Context, dir, root string, g gitSource) (map[string]bool, error) {
	out, err := git(ctx, dir, filepath.Join(root, filepath.FromSlash(g.worktree)), "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	files := map[string]bool{}
	for _, f := range strings.Split(out, "\x00") {
		if f == "" {
			continue
		}
		rel := path.Join(g.worktree, f)
		if !safePath(rel) || !g.in(rel) {
			continue
		}
		files[rel] = true
	}
	return files, nil
}

// checkout writes the files of the index of g that the state does not
// have (its own are the worktree's not committed: kept as they came) —
// written over what is here, never through a link (git's own check).
func checkout(ctx context.Context, dir, root string, g gitSource, files map[string]bool, inState map[string]bool) (int, error) {
	var list bytes.Buffer
	n := 0
	for rel := range files {
		if inState[rel] {
			continue
		}
		list.WriteString(strings.TrimPrefix(rel, g.worktree+"/") + "\x00")
		n++
	}
	if n == 0 {
		return 0, nil
	}
	wt := filepath.Join(root, filepath.FromSlash(g.worktree))
	if _, err := gitIn(ctx, dir, wt, list.Bytes(), "checkout-index", "--force", "--quiet", "-z", "--stdin"); err != nil {
		return 0, err
	}
	return n, nil
}

// withFolders is files and the folders above them (up to the worktree).
func withFolders(files map[string]bool) map[string]bool {
	out := make(map[string]bool, len(files))
	for f := range files {
		for d := f; d != "." && d != "/" && !out[d]; d = path.Dir(d) {
			out[d] = true
		}
	}
	return out
}

// worktrees checks out the worktrees of the repositories of m (gitSources)
// and trashes what is in them out of the state and of the index — git not
// here, said, nothing done to them.
func (p *puller) worktrees(ctx context.Context, m *backup.Manifest, inState map[string]bool, stamp string) error {
	for _, g := range gitSources(m) {
		dir, err := repo(p.root, g)
		if errors.Is(err, errNoGit) {
			p.o.Log("%s: git not found here, the worktree %s not checked out", g.name, g.worktree)
			continue
		}
		if err != nil {
			return fmt.Errorf("backup client: the repository %s: %w", g.name, err)
		}
		files, err := tracked(ctx, dir, p.root, g)
		if err != nil {
			return fmt.Errorf("backup client: the repository %s: %w", g.name, err)
		}
		n, err := checkout(ctx, dir, p.root, g, files, inState)
		if err != nil {
			return fmt.Errorf("backup client: the worktree %s: %w", g.worktree, err)
		}
		p.report.CheckedOut += n
		keep := withFolders(files)
		var out []string
		wt := filepath.Join(p.root, filepath.FromSlash(g.worktree))
		_ = filepath.WalkDir(wt, func(full string, d fs.DirEntry, err error) error {
			if err != nil || full == wt {
				return nil
			}
			rel, _ := filepath.Rel(p.root, full)
			rel = filepath.ToSlash(rel)
			if !g.in(rel) {
				if d.IsDir() {
					return filepath.SkipDir // its git directory: the state's
				}
				return nil
			}
			if !inState[rel] && !keep[rel] {
				out = append(out, rel)
				if d.IsDir() {
					return filepath.SkipDir // trashed whole
				}
			}
			return nil
		})
		for _, rel := range out {
			if err := p.trash(rel, stamp); err != nil {
				return err
			}
			p.report.Trashed++
		}
	}
	return nil
}
