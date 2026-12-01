// Package client is the client of the backup of an application (`app backup
// pull`): it brings a state of the server into a directory with the real
// structure of the application — only what is missing or differs, a file
// moved copied locally, the ones out of the state kept in a trash —, by the
// routes of the backup (admin/packages/backup): its base the client's
// (BACKUP_URL), an access key (BACKUP_KEY) for a session.
package client

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// Dir is the folder of the client in the directory of the copy: its cache
// of sums, its trash, its downloads begun, the manifest of the copy.
const Dir = ".backup"

// ManifestFile is the manifest of the state of the copy, in Dir.
const ManifestFile = "manifest.gz"

// Options are what Pull does.
type Options struct {
	// Base is the address of the backup as this machine reaches it (its
	// routes relative to it): https, or http on this machine (Insecure:
	// any).
	Base string
	// Key is the access key (a session of the state by it).
	Key string
	// State is the state to bring; "" the newest ready and whole.
	State string
	// Dest is the directory of the copy.
	Dest string
	// Workers are the downloads at a time (6).
	Workers int
	// Insecure takes an http address of another machine.
	Insecure bool
	// HTTP is the client (http.DefaultClient).
	HTTP *http.Client
	// Log, when given, is told what is done.
	Log func(format string, args ...any)
	// SelfUpdate makes the program the binary of the state first — of the
	// source AppSource, of its platform, signed by a key trusted
	// (TrustedKeys), over https only (it is run) —:
	// Pull answers *Updated, to run it again. Off by default.
	SelfUpdate bool
	// Executable is the program updated ("": the one running).
	Executable string
	// TrustedKeys are the keys whose signature of the binary the self-update
	// takes (nil: TrustedKeys of the package, set as the program is built).
	TrustedKeys []ed25519.PublicKey
}

// Report is what a pull did.
type Report struct {
	State string
	// Downloaded files and their bytes; Copied, from another path here (a
	// file moved); Fixed, only their mode or time; Kept, as they were.
	Downloaded, Copied, Fixed, Kept int
	Bytes                           int64
	// Trashed: here, out of the state (in a source's folder), now in the
	// trash; Changed: changed on the server since the state (412), left for
	// the next one; Skipped: a path not safe.
	Trashed, Changed, Skipped int
	// CheckedOut: files of the worktree of a repository of the state,
	// written from its index (gitSources).
	CheckedOut int
}

// ErrNotSafe is a path of the manifest the client does not write: absolute,
// with "..", an empty part, or through a link.
var ErrNotSafe = errors.New("backup client: a path not safe")

type puller struct {
	o      Options
	base   *url.URL
	root   string
	mu     sync.Mutex
	token  string
	at     time.Time
	cache  *backup.FileCache
	report Report
	// placed are the files downloaded and put in place, by sum: the source
	// of the other paths of their content
	placed map[backup.Sum]string
}

// Pull brings the state of o into o.Dest.
func Pull(ctx context.Context, o Options) (*Report, error) {
	if o.Workers <= 0 {
		o.Workers = 6
	}
	if o.HTTP == nil {
		o.HTTP = http.DefaultClient
	}
	if o.Log == nil {
		o.Log = func(string, ...any) {}
	}
	if o.Key == "" {
		return nil, errors.New("backup client: no access key")
	}
	u, err := url.Parse(strings.TrimRight(o.Base, "/") + "/")
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("backup client: the address %q", o.Base)
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (o.Insecure || local(u.Hostname()))) {
		return nil, fmt.Errorf("backup client: not https (%s): the key and the data only over TLS", o.Base)
	}
	if err := os.MkdirAll(o.Dest, 0o755); err != nil {
		return nil, err
	}
	root, err := filepath.EvalSymlinks(o.Dest)
	if err != nil {
		return nil, err
	}
	if root, err = filepath.Abs(root); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, Dir, "tmp"), 0o700); err != nil {
		return nil, err
	}
	p := &puller{o: o, base: u, root: root, cache: backup.OpenFileCache(filepath.Join(root, Dir, "sums.gz"))}
	return p.pull(ctx)
}

// local says host is this machine.
func local(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// url is the address of rel, relative to the base (rel as is: the URL
// escapes it once).
func (p *puller) url(rel string) string { return p.base.ResolveReference(&url.URL{Path: rel}).String() }

// do is a request with auth; a status not ok, an error.
func (p *puller) do(ctx context.Context, method, rel, auth string, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, p.url(rel), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+auth)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return p.o.HTTP.Do(req)
}

func (p *puller) json(ctx context.Context, method, rel, auth string, v any) error {
	res, err := p.do(ctx, method, rel, auth, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("backup client: %s %s: %s %s", method, rel, res.Status, strings.TrimSpace(string(b)))
	}
	return json.NewDecoder(res.Body).Decode(v)
}

// session is a token of the state: opened by the key, renewed by itself
// before it ends.
func (p *puller) session(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.token != "" && time.Since(p.at) < 30*time.Minute {
		return p.token, nil
	}
	auth := p.token
	if auth == "" {
		auth = p.o.Key
	}
	var s struct{ Token string }
	if err := p.json(ctx, http.MethodPost, p.report.State+"/session", auth, &s); err != nil {
		return "", err
	}
	p.token, p.at = s.Token, time.Now()
	return p.token, nil
}

func (p *puller) pull(ctx context.Context) (*Report, error) {
	p.report.State = p.o.State
	if p.report.State == "" {
		var l struct{ ID string }
		if err := p.json(ctx, http.MethodGet, "latest", p.o.Key, &l); err != nil {
			return nil, err
		}
		p.report.State = l.ID
	}
	if strings.ContainsAny(p.report.State, "/?#") || p.report.State == "" {
		return nil, fmt.Errorf("backup client: the state %q", p.report.State)
	}
	tok, err := p.session(ctx)
	if err != nil {
		return nil, err
	}
	res, err := p.do(ctx, http.MethodGet, p.report.State+"/manifest", tok, nil)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("backup client: the manifest: %s", res.Status)
	}
	raw, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, err
	}
	m, err := backup.ReadManifest(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	// the manifest of the copy, for what comes after it (restore-db, verify)
	if err := writeFileAtomic(filepath.Join(p.root, Dir, ManifestFile), raw); err != nil {
		return nil, err
	}
	p.o.Log("state %s: %d entries", m.Header.ID, len(m.Entries))
	if p.o.SelfUpdate {
		if u, err := p.selfUpdate(ctx, m); err != nil {
			return nil, err
		} else if u != nil {
			return nil, u
		}
	}

	local, err := p.scan(m)
	if err != nil {
		return nil, err
	}
	var files, links []backup.Entry
	var dirs []backup.Entry
	for _, e := range m.Entries {
		if !safePath(e.Path) {
			p.o.Log("left out (not safe): %q", e.Path)
			p.report.Skipped++
			continue
		}
		switch e.Type {
		case backup.TypeDir:
			dirs = append(dirs, e)
		case backup.TypeFile:
			files = append(files, e)
		case backup.TypeLink:
			links = append(links, e)
		}
	}
	for _, e := range dirs {
		if err := p.mkdir(e.Path, e.Mode); err != nil {
			return nil, err
		}
	}

	// each file: as it is; only its mode or time; copied from another path
	// here (before the trash takes it); else downloaded
	// a content downloaded once: the other paths of the same sum copied
	// from it after (their .part would be the same)
	var get, dups []backup.Entry
	planned := map[backup.Sum]bool{}
	for _, e := range files {
		full, err := p.place(e.Path)
		if err != nil {
			p.o.Log("left out: %q (%v)", e.Path, err)
			p.report.Skipped++
			continue
		}
		if l, ok := local.byPath[e.Path]; ok && l.sum == e.Sum {
			if l.mode != e.Mode.Perm() || !l.mtime.Equal(e.MTime) {
				p.report.Fixed++
				if err := setMeta(full, e); err != nil {
					return nil, err
				}
			} else {
				p.report.Kept++
			}
			continue
		}
		if src, ok := local.bySum[e.Sum]; ok {
			if err := p.copyLocal(src, full, e); err == nil {
				p.report.Copied++
				continue
			}
		}
		if planned[e.Sum] {
			dups = append(dups, e)
			continue
		}
		planned[e.Sum] = true
		get = append(get, e)
	}

	// what is here and not in the state, in a folder of its sources: to the
	// trash (the folders of the state only: nothing else of the directory)
	// the state is its entries and the folders above them (a file of a
	// source may come with no entry of its folders)
	inState := map[string]bool{}
	for _, e := range m.Entries {
		for d := e.Path; d != "." && d != "/" && !inState[d]; d = path.Dir(d) {
			inState[d] = true
		}
	}
	// the highest one out of the state goes whole; what is in it, with it
	stamp := time.Now().UTC().Format("20060102-150405")
	// the worktree of a repository: its files come of its index, after
	// (p.worktrees) — what is out of both, trashed then
	repos := gitSources(m)
	var gone []string
	for _, rel := range local.all {
		if inState[rel] || !local.roots[strings.SplitN(rel, "/", 2)[0]] || under(rel, gone) || inWorktree(repos, rel) {
			continue
		}
		if err := p.trash(rel, stamp); err != nil {
			return nil, err
		}
		gone = append(gone, rel)
		p.report.Trashed++
	}

	if err := p.download(ctx, get); err != nil {
		return nil, err
	}
	if len(dups) > 0 {
		for _, e := range dups {
			p.mu.Lock()
			src, ok := p.placed[e.Sum]
			p.mu.Unlock()
			full, err := p.place(e.Path)
			if !ok || err != nil {
				p.report.Skipped++
				continue
			}
			if err := p.copyLocal(src, full, e); err != nil {
				// its first not here (changed since the state): left for the next
				p.report.Changed++
				continue
			}
			p.report.Copied++
		}
	}
	for _, e := range links {
		full, err := p.place(e.Path)
		if err != nil {
			p.o.Log("left out: %q (%v)", e.Path, err)
			p.report.Skipped++
			continue
		}
		if t, err := os.Readlink(full); err == nil && t == e.Target {
			continue
		}
		_ = os.Remove(full)
		if err := os.Symlink(e.Target, full); err != nil {
			return nil, err
		}
	}
	if err := p.worktrees(ctx, m, inState, stamp); err != nil {
		return nil, err
	}
	// the folders' times after what is in them; the deepest first
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i].Path) > len(dirs[j].Path) })
	for _, e := range dirs {
		_ = os.Chtimes(filepath.Join(p.root, filepath.FromSlash(e.Path)), e.MTime, e.MTime)
	}
	_ = os.WriteFile(filepath.Join(p.root, Dir, "state"), []byte(p.report.State+"\n"), 0o600)
	if err := p.cache.Save(); err != nil {
		p.o.Log("the cache of the sums not saved: %v", err)
	}
	return &p.report, nil
}

// inWorktree says rel is in the worktree of one of repos (not its git
// directory).
func inWorktree(repos []gitSource, rel string) bool {
	for _, g := range repos {
		if g.in(rel) {
			return true
		}
	}
	return false
}

// under says rel is in one of the folders dirs.
func under(rel string, dirs []string) bool {
	for _, d := range dirs {
		if strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}

// safePath: relative, clean, no "..", no empty part, no ":" (a stream of
// Windows), not the client's own (its folder, the app.backup.yml of the
// copy) — told apart as a file system that ignores the case or the dots
// and spaces at the end of a name would (one of them is the same file).
func safePath(rel string) bool {
	if rel == "" || strings.HasPrefix(rel, "/") || path.Clean(rel) != rel || rel == "." || strings.ContainsAny(rel, ":\\") {
		return false
	}
	parts := strings.Split(rel, "/")
	for _, s := range parts {
		if s == "" || s == "." || s == ".." || shortName(s) {
			return false
		}
	}
	return !strings.EqualFold(fold(parts[0]), Dir) && !strings.EqualFold(fold(rel), AppBackupYML)
}

// shortName says s looks like a short name of Windows (8.3: "APP~1.YML"),
// which may be another file's.
func shortName(s string) bool {
	i := strings.IndexByte(s, '~')
	return i >= 0 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9'
}

// fold is a name as a file system that drops the dots and the spaces at its
// end sees it.
func fold(name string) string { return strings.TrimRight(name, ". ") }

// place is the path of rel in the copy, its folders made — none a link (the
// real folder in the copy) —; rel itself not a folder.
func (p *puller) place(rel string) (string, error) {
	full := filepath.Join(p.root, filepath.FromSlash(rel))
	dir := filepath.Dir(full)
	if err := p.mkdirs(dir); err != nil {
		return "", err
	}
	if fi, err := os.Lstat(full); err == nil && fi.IsDir() {
		return "", fmt.Errorf("%w: a folder there", ErrNotSafe)
	}
	if protected(p.root, full) || protected(p.root, dir) {
		return "", fmt.Errorf("%w: the client's own", ErrNotSafe)
	}
	return full, nil
}

// protected says full is — by any name the file system gives it (its case,
// a short name of Windows) — the client's folder (or in it) or the
// app.backup.yml of the copy: the same file (os.SameFile), not the same
// name.
func protected(root, full string) bool {
	fi, err := os.Lstat(full)
	if err != nil {
		return false
	}
	if c, err := os.Lstat(filepath.Join(root, AppBackupYML)); err == nil && os.SameFile(fi, c) {
		return true
	}
	own, err := os.Lstat(filepath.Join(root, Dir))
	if err != nil {
		return false
	}
	for d := full; d != root && strings.HasPrefix(d, root+string(filepath.Separator)); d = filepath.Dir(d) {
		if di, err := os.Lstat(d); err == nil && os.SameFile(di, own) {
			return true
		}
	}
	return false
}

// mkdirs makes the folders of dir under the root, refusing a link on the
// way.
func (p *puller) mkdirs(dir string) error {
	rel, err := filepath.Rel(p.root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ErrNotSafe
	}
	cur := p.root
	if rel == "." {
		return nil
	}
	for _, s := range strings.Split(rel, string(filepath.Separator)) {
		cur = filepath.Join(cur, s)
		fi, err := os.Lstat(cur)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if err := os.Mkdir(cur, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
		case err != nil:
			return err
		case fi.Mode()&fs.ModeSymlink != 0:
			return fmt.Errorf("%w: a link on the way (%s)", ErrNotSafe, cur)
		case !fi.IsDir():
			return fmt.Errorf("%w: a file on the way (%s)", ErrNotSafe, cur)
		}
	}
	return nil
}

func (p *puller) mkdir(rel string, mode fs.FileMode) error {
	full := filepath.Join(p.root, filepath.FromSlash(rel))
	if err := p.mkdirs(full); err != nil {
		p.o.Log("left out: %q (%v)", rel, err)
		p.report.Skipped++
		return nil
	}
	return os.Chmod(full, mode.Perm())
}

// setMeta gives the file at full the mode and the time of e (it is a file:
// never a link followed).
func setMeta(full string, e backup.Entry) error {
	fi, err := os.Lstat(full)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%w: not a file (%s)", ErrNotSafe, full)
	}
	if err := os.Chmod(full, e.Mode.Perm()); err != nil {
		return err
	}
	return os.Chtimes(full, e.MTime, e.MTime)
}

// copyLocal makes full a copy of the file src here (a file moved): its sum
// checked, then put in place.
func (p *puller) copyLocal(src, full string, e backup.Entry) error {
	tmp, err := os.CreateTemp(filepath.Join(p.root, Dir, "tmp"), "copy-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	// the source a file here, never a link followed; no more than the size
	// of the entry read
	in, err := os.OpenFile(src, os.O_RDONLY|syscallNoFollow, 0)
	if err != nil {
		tmp.Close()
		return err
	}
	if fi, err := in.Stat(); err != nil || !fi.Mode().IsRegular() {
		in.Close()
		tmp.Close()
		return fmt.Errorf("%w: %s not a file", ErrNotSafe, src)
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, h), io.LimitReader(in, e.Size+1))
	in.Close()
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if backup.Sum(h.Sum(nil)) != e.Sum {
		return errors.New("changed")
	}
	return p.put(tmp.Name(), full, e)
}

// put renames tmp to full (its link, when one is there, replaced: never
// followed) and gives it e's mode and time.
func (p *puller) put(tmp, full string, e backup.Entry) error {
	if err := os.Chmod(tmp, e.Mode.Perm()); err != nil {
		return err
	}
	if err := os.Chtimes(tmp, e.MTime, e.MTime); err != nil {
		return err
	}
	return os.Rename(tmp, full)
}

// trash moves rel (here, out of the state) to the trash of the stamp.
func (p *puller) trash(rel, stamp string) error {
	src := filepath.Join(p.root, filepath.FromSlash(rel))
	dst := filepath.Join(p.root, Dir, "trash", stamp, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	p.o.Log("to the trash: %s", rel)
	return os.Rename(src, dst)
}

// download brings the files, Workers at a time: each with If-Match, resumed
// (Range, If-Range) from its download begun, its sum checked, put in place.
func (p *puller) download(ctx context.Context, files []backup.Entry) error {
	if len(files) == 0 {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan backup.Entry)
	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	for i := 0; i < p.o.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				if err := p.fetch(ctx, e); err != nil {
					once.Do(func() { first = fmt.Errorf("%s: %w", e.Path, err); cancel() })
				}
			}
		}()
	}
	for _, e := range files {
		select {
		case jobs <- e:
		case <-ctx.Done():
		}
	}
	close(jobs)
	wg.Wait()
	return first
}

var errChanged = errors.New("changed since the state")

func (p *puller) fetch(ctx context.Context, e backup.Entry) error {
	full, err := p.place(e.Path)
	if err != nil {
		p.mu.Lock()
		p.report.Skipped++
		p.mu.Unlock()
		return nil
	}
	part := filepath.Join(p.root, Dir, "tmp", e.Sum.String()+".part")
	n, err := p.downloadTo(ctx, e, part)
	if errors.Is(err, errChanged) {
		p.o.Log("changed since the state, left for the next: %s", e.Path)
		p.mu.Lock()
		p.report.Changed++
		p.mu.Unlock()
		return nil
	}
	if err != nil {
		return err
	}
	if err := p.put(part, full, e); err != nil {
		return err
	}
	p.mu.Lock()
	if p.placed == nil {
		p.placed = map[backup.Sum]string{}
	}
	p.placed[e.Sum] = full
	p.report.Downloaded++
	p.report.Bytes += n
	p.mu.Unlock()
	return nil
}

// downloadTo brings the file of e into part — resumed (Range, If-Range)
// from what part has, asked with If-Match (changed since the state:
// errChanged) —, its sum checked: the bytes brought.
func (p *puller) downloadTo(ctx context.Context, e backup.Entry, part string) (int64, error) {
	var have int64
	if fi, err := os.Lstat(part); err == nil && fi.Mode().IsRegular() {
		have = fi.Size()
	} else if err == nil {
		return 0, fmt.Errorf("%w: %s not a file", ErrNotSafe, part)
	}
	if have > e.Size {
		os.Remove(part)
		have = 0
	}
	n := int64(0)
	if have < e.Size || e.Size == 0 {
		tok, err := p.session(ctx)
		if err != nil {
			return 0, err
		}
		hdr := map[string]string{"If-Match": `"` + e.Sum.String() + `"`}
		if have > 0 {
			hdr["Range"] = fmt.Sprintf("bytes=%d-", have)
			hdr["If-Range"] = `"` + e.Sum.String() + `"`
		}
		res, err := p.do(ctx, http.MethodGet, p.report.State+"/files/"+e.Path, tok, hdr)
		if err != nil {
			return 0, err
		}
		defer res.Body.Close()
		flags := os.O_WRONLY | os.O_CREATE
		switch res.StatusCode {
		case http.StatusOK:
			flags |= os.O_TRUNC
		case http.StatusPartialContent:
			flags |= os.O_APPEND
		case http.StatusPreconditionFailed:
			os.Remove(part)
			return 0, errChanged
		default:
			return 0, fmt.Errorf("%s", res.Status)
		}
		f, err := os.OpenFile(part, flags, 0o600)
		if err != nil {
			return 0, err
		}
		n, err = io.Copy(f, res.Body)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return n, err
		}
	}
	if _, err := os.Stat(part); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(part, nil, 0o600); err != nil {
			return n, err
		}
	}
	fi, err := os.Lstat(part)
	if err != nil {
		return n, err
	}
	if s, err := backup.SumFile(nil, part, fi); err != nil || s != e.Sum {
		os.Remove(part)
		return n, fmt.Errorf("a wrong sum: downloaded again next time")
	}
	return n, nil
}

// localFile is a file here: its sum, its mode, its time.
type localFile struct {
	sum   backup.Sum
	mode  fs.FileMode
	mtime time.Time
}

// localIndex is what is here in the folders of the state's sources: the
// files by path and by sum, every path, the roots.
type localIndex struct {
	byPath map[string]localFile
	bySum  map[backup.Sum]string
	all    []string
	roots  map[string]bool
}

// scan reads what is here in the folders of the state (the first part of
// its paths): the sums by the cache, links never followed.
func (p *puller) scan(m *backup.Manifest) (*localIndex, error) {
	ix := &localIndex{byPath: map[string]localFile{}, bySum: map[backup.Sum]string{}, roots: map[string]bool{}}
	for _, e := range m.Entries {
		if safePath(e.Path) {
			ix.roots[strings.SplitN(e.Path, "/", 2)[0]] = true
		}
	}
	for r := range ix.roots {
		start := filepath.Join(p.root, r)
		fi, err := os.Lstat(start)
		if err != nil {
			continue
		}
		if !fi.IsDir() {
			ix.add(p, r, start, fi)
			continue
		}
		err = filepath.WalkDir(start, func(full string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(p.root, full)
			rel = filepath.ToSlash(rel)
			if full == start {
				ix.all = append(ix.all, rel)
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return nil
			}
			ix.add(p, rel, full, fi)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	// the highest first: a folder out of the state trashed whole, before
	// what is in it
	sort.Slice(ix.all, func(i, j int) bool { return strings.Count(ix.all[i], "/") < strings.Count(ix.all[j], "/") })
	return ix, nil
}

func (ix *localIndex) add(p *puller, rel, full string, fi fs.FileInfo) {
	ix.all = append(ix.all, rel)
	if !fi.Mode().IsRegular() {
		return
	}
	s, err := backup.SumFile(p.cache, full, fi)
	if err != nil {
		return
	}
	ix.byPath[rel] = localFile{sum: s, mode: fi.Mode().Perm(), mtime: fi.ModTime()}
	if _, ok := ix.bySum[s]; !ok {
		ix.bySum[s] = full
	}
}

// writeFileAtomic writes data to p whole or not at all (a file beside,
// renamed), 0600.
func writeFileAtomic(p string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(p), filepath.Base(p)+".*")
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Close()
	} else {
		f.Close()
	}
	if err == nil {
		err = os.Rename(f.Name(), p)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
