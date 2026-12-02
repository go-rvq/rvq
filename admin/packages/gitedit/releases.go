package gitedit

import (
	"archive/tar"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Releases are the site's files of a bare repository served by releases
// (go-rvq/hermon-cms#2): a directory of each commit published
// (Dir/<commit>, its files as `git archive` gives them, read only) and the
// link the site serves (Link -> Dir/<commit>), swapped at once on a
// publishing. A request sees the files of the commit before, or of the one
// after, whole — never a mix —; going back is the link to a release kept.
//
// What reads the site resolves the link once per request
// (filepath.EvalSymlinks): two files read through the link across a swap may
// be of two releases.
type Releases struct {
	// GitDir is the repository (bare): what the admin and a push update.
	GitDir string
	// Dir holds the releases, one directory each, and their history.
	Dir string
	// Link is the link the site serves (public).
	Link string
	// Keep is how many releases are kept, the current and the one before
	// always among them (DefaultKeep when 0).
	Keep int

	// mu is held while the link moves or releases are made or pruned.
	mu sync.Mutex
}

// DefaultKeep is how many releases are kept when Keep is 0.
const DefaultKeep = 3

// historyFile is the history of the switches of the link, in Dir: a line
// each, "<commit> <unix seconds>", the last the current.
const historyFile = ".history"

// commitRe is the name of a release: a commit's full id.
var commitRe = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// ErrNoRelease says the release asked for is not kept.
var ErrNoRelease = errors.New("gitedit: no such release")

// ErrLinkNotLink says the path of the link is a directory or a file — the
// worktree before the releases: migrated first.
var ErrLinkNotLink = errors.New("gitedit: the site's path is not a link: migrate it to releases first")

// Release is a release kept.
type Release struct {
	// Commit is its commit.
	Commit string
	// At is when it was last made the current; zero when never.
	At time.Time
	// Current says the link is it.
	Current bool
}

func (s *Releases) keep() int {
	if s.Keep <= 0 {
		return DefaultKeep
	}
	return s.Keep
}

// Path is the directory of the release of commit.
func (s *Releases) Path(commit string) string { return filepath.Join(s.Dir, commit) }

// Publish makes the release of commit (a commit id, or a name git resolves:
// a branch, HEAD), makes it the current and prunes the old ones; its full id
// returned.
func (s *Releases) Publish(ctx context.Context, commit string) (string, error) {
	id, err := s.resolve(ctx, commit)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.make(ctx, id); err != nil {
		return "", err
	}
	if err := s.switchTo(id); err != nil {
		return "", err
	}
	return id, s.prune()
}

// Rollback makes the release of commit — kept — the current.
func (s *Releases) Rollback(commit string) error {
	if !commitRe.MatchString(commit) {
		return ErrNoRelease
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, err := os.Stat(s.Path(commit)); err != nil || !st.IsDir() {
		return ErrNoRelease
	}
	return s.switchTo(commit)
}

// Current is the commit of the release the link is; "" when there is no
// link yet.
func (s *Releases) Current() (string, error) {
	target, err := os.Readlink(s.Link)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		if st, serr := os.Lstat(s.Link); serr == nil && st.Mode()&fs.ModeSymlink == 0 {
			return "", ErrLinkNotLink
		}
		return "", err
	}
	return filepath.Base(target), nil
}

// List are the releases kept: by when each was last made the current, the
// newest first; one never made the current, last.
func (s *Releases) List() ([]Release, error) {
	cur, err := s.Current()
	if err != nil && !errors.Is(err, ErrLinkNotLink) {
		return nil, err
	}
	at, order, err := s.history()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	kept := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() && commitRe.MatchString(e.Name()) {
			kept[e.Name()] = true
		}
	}
	var out []Release
	for _, c := range order {
		if kept[c] {
			out = append(out, Release{Commit: c, At: at[c], Current: c == cur})
			delete(kept, c)
		}
	}
	for _, e := range entries {
		if kept[e.Name()] {
			out = append(out, Release{Commit: e.Name(), Current: e.Name() == cur})
		}
	}
	return out, nil
}

// Prune removes the releases beyond Keep (and what a making left half done):
// the current and the one before always kept.
func (s *Releases) Prune() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prune()
}

func (s *Releases) prune() error {
	list, err := s.List()
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	_, order, err := s.history()
	if err != nil {
		return err
	}
	// the current and the one before it (the last two switched to)
	for i := 0; i < len(order) && i < 2; i++ {
		keep[order[i]] = true
	}
	for _, r := range list {
		if r.Current {
			keep[r.Commit] = true
		}
	}
	for _, r := range list {
		if len(keep) >= s.keep() {
			break
		}
		keep[r.Commit] = true
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case e.IsDir() && commitRe.MatchString(name) && !keep[name],
			strings.HasSuffix(name, ".tmp"):
			if err := removeAll(filepath.Join(s.Dir, name)); err != nil {
				return err
			}
		}
	}
	return s.compactHistory(keep)
}

// resolve is the full id of the commit rev of the repository.
func (s *Releases) resolve(ctx context.Context, rev string) (string, error) {
	out, err := git(ctx, s.runDir(), "--git-dir="+s.gitDir(), "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("gitedit: no commit %q: %w", rev, err)
	}
	return strings.TrimSpace(out), nil
}

// gitDir is the repository, its path absolute: git runs in runDir.
func (s *Releases) gitDir() string {
	if p, err := filepath.Abs(s.GitDir); err == nil {
		return p
	}
	return s.GitDir
}

// runDir is the directory git runs in: the parent of the repository.
func (s *Releases) runDir() string { return filepath.Dir(s.gitDir()) }

// make extracts the files of commit id into its release, once: in a
// directory beside it, renamed to it when whole, read only.
func (s *Releases) make(ctx context.Context, id string) error {
	dst := s.Path(id)
	if st, err := os.Stat(dst); err == nil && st.IsDir() {
		return nil
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	if err := removeAll(tmp); err != nil {
		return err
	}
	if err := os.Mkdir(tmp, 0o755); err != nil {
		return err
	}
	if err := s.extract(ctx, id, tmp); err != nil {
		_ = removeAll(tmp)
		return err
	}
	if err := readOnly(tmp); err != nil {
		_ = removeAll(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

// extract writes the files of the commit id into dir: `git archive` read
// here — paths out of dir and links leading out of it refused.
func (s *Releases) extract(ctx context.Context, id, dir string) error {
	cmd := exec.CommandContext(ctx, "git", "--git-dir="+s.gitDir(), "archive", "--format=tar", id)
	cmd.Dir = s.runDir()
	cmd.Env = append(gitEnv(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	xerr := untar(out, dir)
	// the rest read, so git ends
	_, _ = io.Copy(io.Discard, out)
	if werr := cmd.Wait(); werr != nil {
		return fmt.Errorf("git archive %s: %w: %s", id, werr, strings.TrimSpace(stderr.String()))
	}
	return xerr
}

// untar writes the archive r into dir: directories, files (their mode's
// execute bit kept) and links; anything else refused. Every write goes by an
// os.Root of dir — a path through a link that leads out of it refused —, and
// each link, once all are there, must lead to something inside dir (a chain
// of links each local on its own, a -> b/.. and b -> c/.., may not; nor one
// to nothing).
func untar(r io.Reader, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	var links []string
	tr := tar.NewReader(r)
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hd.Typeflag == tar.TypeXGlobalHeader {
			continue // git's comment: the commit id
		}
		name := filepath.Clean(filepath.FromSlash(hd.Name))
		if !filepath.IsLocal(name) {
			return fmt.Errorf("gitedit: a path out of the release: %q", hd.Name)
		}
		parent := filepath.Dir(name)
		switch hd.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := root.MkdirAll(parent, 0o755); err != nil {
				return err
			}
			mode := fs.FileMode(0o644)
			if hd.Mode&0o111 != 0 {
				mode = 0o755
			}
			f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			_, err = io.Copy(f, tr)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return err
			}
		case tar.TypeSymlink:
			target := filepath.FromSlash(hd.Linkname)
			if filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(parent, target)) {
				return fmt.Errorf("gitedit: a link out of the release: %q -> %q", hd.Name, hd.Linkname)
			}
			if err := root.MkdirAll(parent, 0o755); err != nil {
				return err
			}
			if err := root.Symlink(target, name); err != nil {
				return err
			}
			links = append(links, name)
		default:
			return fmt.Errorf("gitedit: %q: an entry of type %q", hd.Name, hd.Typeflag)
		}
	}
	return linksInside(dir, links)
}

// linksInside refuses a link of dir that leads out of it, resolved as the
// site would, and one that leads nowhere: what it would name is not known
// (a file made later, out of the release).
func linksInside(dir string, links []string) error {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	for _, name := range links {
		to, err := filepath.EvalSymlinks(filepath.Join(real, name))
		if err != nil {
			return fmt.Errorf("gitedit: a link to nothing: %q: %w", filepath.ToSlash(name), err)
		}
		if rel, err := filepath.Rel(real, to); err != nil || !filepath.IsLocal(rel) && rel != "." {
			return fmt.Errorf("gitedit: a link out of the release: %q", filepath.ToSlash(name))
		}
	}
	return nil
}

// readOnly takes the write permission of what is under dir, dir too: the
// files, then the directories, the deepest first.
func readOnly(dir string) error {
	var dirs []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.Type()&fs.ModeSymlink != 0:
			return nil
		case d.IsDir():
			dirs = append(dirs, p)
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.Chmod(p, info.Mode().Perm()&^0o222)
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Chmod(dirs[i], 0o555); err != nil {
			return err
		}
	}
	return nil
}

// removeAll removes p, a release read only: its directories given back
// their write permission first.
func removeAll(p string) error {
	_ = filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(q, 0o755)
		}
		return nil
	})
	return os.RemoveAll(p)
}

// switchTo makes the link the release of id: a link made beside it, renamed
// over it — at once.
func (s *Releases) switchTo(id string) error {
	if st, err := os.Lstat(s.Link); err == nil && st.Mode()&fs.ModeSymlink == 0 {
		return ErrLinkNotLink
	}
	target, err := filepath.Rel(filepath.Dir(s.Link), s.Path(id))
	if err != nil {
		target = s.Path(id)
	}
	tmp := s.Link + ".next"
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.Link); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return s.record(id)
}

// record adds id to the history of the switches.
func (s *Releases) record(id string) error {
	f, err := os.OpenFile(filepath.Join(s.Dir, historyFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s %d\n", id, time.Now().Unix())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// history is when each commit was last switched to, and the commits by it,
// the last first.
func (s *Releases) history() (at map[string]time.Time, order []string, err error) {
	at = map[string]time.Time{}
	f, err := os.Open(filepath.Join(s.Dir, historyFile))
	if errors.Is(err, fs.ErrNotExist) {
		return at, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	for i := len(lines) - 1; i >= 0; i-- {
		c, ts, ok := strings.Cut(lines[i], " ")
		if !ok || !commitRe.MatchString(c) {
			continue
		}
		if _, seen := at[c]; seen {
			continue
		}
		sec, _ := strconv.ParseInt(ts, 10, 64)
		at[c] = time.Unix(sec, 0)
		order = append(order, c)
	}
	return at, order, nil
}

// compactHistory rewrites the history with the releases kept only, a line
// each, in its order.
func (s *Releases) compactHistory(keep map[string]bool) error {
	at, order, err := s.history()
	if err != nil || len(order) == 0 {
		return err
	}
	var b strings.Builder
	for i := len(order) - 1; i >= 0; i-- {
		if c := order[i]; keep[c] {
			fmt.Fprintf(&b, "%s %d\n", c, at[c].Unix())
		}
	}
	p := filepath.Join(s.Dir, historyFile)
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
