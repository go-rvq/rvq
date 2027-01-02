package gitedit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	fs_tools "github.com/go-rvq/rvq/admin/packages/fs-tools"
	"github.com/go-rvq/rvq/admin/presets"
)

// ActionGit is reaching the files by git (cloning, pushing): asked before
// anything else of a repository by git (GitRepo, DraftGitRepo).
const ActionGit = "Git"

// emptyTree is git's tree of no file: what a branch created is compared with.
const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// maxDenied is how many files a refusal names.
const maxDenied = 20

// allowedAction says whether r may do the page's action ("!git").
func (b *Builder) allowedAction(r *http.Request, action string) bool {
	if ok, decided := b.actionsAllowed(r, action); decided {
		return ok
	}
	ver := b.page.Page().ActionVerifier(r, presets.ActionPerm(action))
	return ver == nil || ver.Allowed()
}

// gitAllowed is the permission of a repository by git: !git first; reading
// asks @get of every file of rev (a clone is the whole repository: a path the
// user may not see is not cloned at all); writing asks extra (!publish of the
// one the site serves) — and, each file of a push, what the IDE asks
// (checkPush).
func (b *Builder) gitAllowed(r *http.Request, a fs_tools.GitAccess, gitDir, workTree, rev string, extra ...string) bool {
	if !b.allowedAction(r, ActionGit) {
		return false
	}
	if a == fs_tools.GitWrite {
		for _, action := range extra {
			if !b.allowedAction(r, action) {
				return false
			}
		}
		return true
	}
	if !b.AllowedOp(r, IdeRead, "") {
		return false
	}
	args := []string{"--git-dir=" + gitDir}
	if workTree != "" {
		// over a core.worktree of another machine
		args = append(args, "--work-tree="+workTree)
	}
	// a repository of no commit yet (no ref at all): no file to ask of, its
	// clone is empty
	if refs, err := git(r.Context(), gitDir, append(args[:len(args):len(args)], "for-each-ref", "--count=1")...); err != nil {
		return false
	} else if strings.TrimSpace(refs) == "" {
		return true
	}
	out, err := git(r.Context(), gitDir, append(args, "ls-tree", "-r", "-z", "--name-only", rev)...)
	if err != nil {
		return false
	}
	for _, p := range strings.Split(strings.TrimRight(out, "\x00"), "\x00") {
		if p != "" && !b.AllowedOp(r, IdeRead, p) {
			return false
		}
	}
	return true
}

// fileChange is a file a push changes: what it asks (create, edit…) of its
// path, and of where a rename puts it.
type fileChange struct {
	op       IdeOp
	path, to string
}

// pushChanges are the files changed from old to next (a ref created: from
// no file), renames found.
func pushChanges(ctx context.Context, rc *fs_tools.GitReceive, old, next string) ([]fileChange, error) {
	if old == fs_tools.ZeroID {
		old = emptyTree
	}
	out, err := rc.Git(ctx, "diff-tree", "-r", "-z", "-M", "--name-status", "--no-commit-id", old, next)
	if err != nil {
		return nil, err
	}
	f := strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	var changes []fileChange
	for i := 0; i < len(f); i++ {
		status := f[i]
		if status == "" || i+1 >= len(f) {
			continue
		}
		switch status[0] {
		case 'R', 'C':
			if i+2 >= len(f) {
				return nil, fmt.Errorf("diff-tree: %q", out)
			}
			from, to := f[i+1], f[i+2]
			i += 2
			if status[0] == 'C' {
				changes = append(changes, fileChange{op: IdeCreate, path: to})
				continue
			}
			changes = append(changes, fileChange{op: renameOp(from, to), path: from, to: to})
			if !strings.HasPrefix(status, "R100") {
				// renamed and changed
				changes = append(changes, fileChange{op: IdeEdit, path: to})
			}
		case 'A':
			changes = append(changes, fileChange{op: IdeCreate, path: f[i+1]})
			i++
		case 'D':
			changes = append(changes, fileChange{op: IdeDelete, path: f[i+1]})
			i++
		default: // M, T: changed
			changes = append(changes, fileChange{op: IdeEdit, path: f[i+1]})
			i++
		}
	}
	return changes, nil
}

// checkPush refuses a push that is not a fast-forward of branch, alone, or
// changes a file the user may not (AllowedOp, as the IDE asks: create, edit,
// rename, move, delete — of each path); the refusal names the files.
func (b *Builder) checkPush(ctx context.Context, rc *fs_tools.GitReceive, branch string) error {
	var denied []string
	for _, u := range rc.Updates {
		if u.Ref != "refs/heads/"+branch {
			return fmt.Errorf("only the branch %s is pushed here, not %s", branch, u.Ref)
		}
		if u.New == fs_tools.ZeroID {
			return fmt.Errorf("the branch %s is not deleted", branch)
		}
		if u.Old != fs_tools.ZeroID {
			if _, err := rc.Git(ctx, "merge-base", "--is-ancestor", u.Old, u.New); err != nil {
				return errors.New("not a fast-forward: pull (fetch and merge or rebase) first")
			}
		}
		changes, err := pushChanges(ctx, rc, u.Old, u.New)
		if err != nil {
			return err
		}
		for _, c := range changes {
			for _, p := range []string{c.path, c.to} {
				if p != "" && !b.AllowedOp(rc.Request, c.op, p) {
					denied = append(denied, fmt.Sprintf("%s: no permission (%s)", p, opPerms[c.op]))
				}
			}
		}
	}
	if len(denied) > 0 {
		more := ""
		if len(denied) > maxDenied {
			more = fmt.Sprintf("\n… and %d more", len(denied)-maxDenied)
			denied = denied[:maxDenied]
		}
		return errors.New(strings.Join(denied, "\n") + more)
	}
	return nil
}

// validatePush says whether the files of each commit pushed work (Validate:
// the templates compile), checked out in a directory of their own.
func (b *Builder) validatePush(ctx context.Context, rc *fs_tools.GitReceive) error {
	if b.Validate == nil {
		return nil
	}
	for _, u := range rc.Updates {
		tmp, err := os.MkdirTemp("", "gitedit-push-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		files := filepath.Join(tmp, "files") + string(filepath.Separator)
		// an index and a worktree of their own — the repository may be bare
		// (by releases): checkout-index asks for one (the files go to the
		// prefix, absolute)
		env := append(append([]string{}, rc.Env...), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"), "GIT_WORK_TREE="+tmp)
		for _, args := range [][]string{{"read-tree", u.New}, {"checkout-index", "-a", "-f", "--prefix=" + files}} {
			cmd := exec.CommandContext(ctx, "git", args...)
			cmd.Dir, cmd.Env = rc.GitDir, env
			var errb bytes.Buffer
			cmd.Stderr = &errb
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
			}
		}
		if err := b.Validate(context.WithValue(ctx, repoKeyCtx{}, b.repoKey(rc.Request)), files); err != nil {
			return fmt.Errorf("the files pushed do not work: %w", err)
		}
	}
	return nil
}

// GitRepo is the repository the site serves, by git at <admin>/<name>.git: a
// push to it publishes — with what the page's Publish asks: !git and
// !publish, a fast-forward, the site's files as committed, the files working
// (Validate), and of each file changed what the IDE asks of it. One at a time
// with the page's publishing (Repo.Lock).
func (b *Builder) GitRepo(name string) *fs_tools.GitRepo {
	repoOf := func(r *http.Request) (*Repo, string, error) {
		repo, err := b.repo(r)
		if err != nil {
			return nil, "", err
		}
		dir, err := filepath.Abs(repo.GitDir)
		return repo, dir, err
	}
	var mw []func(http.Handler) http.Handler
	if b.Keyed() {
		// of an editor by key: "name/{key...}", the key in the request
		if !strings.HasSuffix(name, "/"+fs_tools.GitKeyPathPattern) {
			name += "/" + fs_tools.GitKeyPathPattern
		}
		mw = append(mw, b.keyedGit(false))
	}
	mw = append(mw, func(next http.Handler) http.Handler {
		// a push, the whole of it: no publishing meanwhile
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/git-receive-pack") {
				if repo, err := b.repo(r); err == nil {
					repo.Lock()
					defer repo.Unlock()
				}
			}
			next.ServeHTTP(w, r)
		})
	})
	return &fs_tools.GitRepo{
		Name: name,
		Dir: func(r *http.Request) (string, error) {
			_, dir, err := repoOf(r)
			return dir, err
		},
		Allowed: func(r *http.Request, a fs_tools.GitAccess) bool {
			repo, dir, err := repoOf(r)
			if err != nil {
				return false
			}
			work := ""
			if repo.Releases == nil {
				if work, err = filepath.Abs(repo.WorkTree); err != nil {
					return false
				}
			}
			return b.gitAllowed(r, a, dir, work, repo.branch(), ActionPublish)
		},
		Middleware: mw,
		// its worktree the site's (over a core.worktree of another machine),
		// moved by PostReceive: git leaves it as it is; by releases, none
		// (bare: PostReceive makes the release); of an editor by key, the
		// worktree of each (its GIT_WORK_TREE in the config of the push)
		Env: b.receiveEnv(),
		EnvOf: func(r *http.Request) []string {
			if !b.Keyed() {
				return nil
			}
			repo, err := b.repo(r)
			if err != nil || repo.Releases != nil {
				return nil
			}
			return []string{"GIT_WORK_TREE=" + absPath(repo.WorkTree)}
		},
		Config: b.receiveConfig(),
		PreReceive: func(ctx context.Context, rc *fs_tools.GitReceive) error {
			repo, err := b.repo(rc.Request)
			if err != nil {
				return err
			}
			if err := b.checkPush(ctx, rc, repo.branch()); err != nil {
				return err
			}
			if err := b.checkSignatures(ctx, rc); err != nil {
				return err
			}
			if err := repo.SiteClean(ctx); err != nil {
				return err
			}
			return b.validatePush(ctx, rc)
		},
		PostReceive: func(ctx context.Context, rc *fs_tools.GitReceive) {
			repo, err := b.repo(rc.Request)
			if err != nil {
				return
			}
			for _, u := range rc.Updates {
				if err := repo.Advance(ctx, u.Old, u.New); err != nil {
					slog.Error("gitedit: the site's files after a push", "from", u.Old, "to", u.New, "error", err)
				}
			}
		},
	}
}

// receiveEnv is the environment of a push to the repository the site
// serves: its worktree; none by releases (bare).
func (b *Builder) receiveEnv() []string {
	if b.Keyed() || b.Repo.Releases != nil {
		return nil
	}
	return []string{"GIT_WORK_TREE=" + absPath(b.Repo.WorkTree)}
}

// receiveConfig is the configuration of git of a push to the repository
// the site serves.
func (b *Builder) receiveConfig() []string {
	return []string{"receive.denyCurrentBranch=ignore", "receive.denyNonFastForwards=true", "receive.denyDeletes=true"}
}

// DraftGitRepo is the draft of the user of the request, by git at
// <admin>/<name>.git (made the first time; of an editor by key,
// <admin>/<name>/<key>.git): a push to it changes the draft —
// seen by the editor and the preview at once —, published from the page. It
// asks !git and, of each file changed, what the IDE asks; refused while the
// draft has changes not committed, or of a commit that does not say who made
// it on the site (Site-User).
func (b *Builder) DraftGitRepo(name string) *fs_tools.GitRepo {
	if b.Keyed() {
		if !strings.HasSuffix(name, "/"+fs_tools.GitKeyPathPattern) {
			name += "/" + fs_tools.GitKeyPathPattern
		}
		g := b.draftGitRepo(name)
		g.Middleware = append([]func(http.Handler) http.Handler{b.keyedGit(false)}, g.Middleware...)
		return g
	}
	return b.draftGitRepo(name)
}

// DraftsGitRepo is the draft of another user, by git at
// <admin>/<base>/<key>.git — name "<base>/{key}" (fs_tools.GitKeyPattern) —:
// shared with the user of the request, or any with !drafts (as the page of
// their draft); as DraftGitRepo otherwise, its commits by whoever pushes them.
func (b *Builder) DraftsGitRepo(name string) *fs_tools.GitRepo {
	if b.Keyed() {
		// of an editor by key: <base>/<key>/<user>.git (keyedGit)
		if !strings.HasSuffix(name, "/"+fs_tools.GitKeyPathPattern) {
			name += "/" + fs_tools.GitKeyPathPattern
		}
		g := b.draftGitRepo(name)
		g.Middleware = append([]func(http.Handler) http.Handler{b.keyedGit(true)}, g.Middleware...)
		return g
	}
	if !strings.HasSuffix(name, "/"+fs_tools.GitKeyPattern) {
		name += "/" + fs_tools.GitKeyPattern
	}
	return b.draftGitRepo(name)
}

func (b *Builder) draftGitRepo(name string) *fs_tools.GitRepo {
	draftDir := func(r *http.Request) (string, error) {
		d, _, err := b.Draft(r)
		if err != nil {
			return "", err
		}
		return filepath.Abs(d.Dir)
	}
	return &fs_tools.GitRepo{
		Name: name,
		Dir:  draftDir,
		Allowed: func(r *http.Request, a fs_tools.GitAccess) bool {
			dir, err := draftDir(r)
			return err == nil && b.gitAllowed(r, a, filepath.Join(dir, ".git"), "", "HEAD")
		},
		Middleware: []func(http.Handler) http.Handler{func(next http.Handler) http.Handler {
			// a push, the whole of it: the draft held (another user on it waits)
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/git-receive-pack") {
					if owner, _ := b.ownerKey(r); b.mayReach(r, owner) {
						defer b.lockDraft(b.repoName(r) + "/" + owner)()
					}
				}
				next.ServeHTTP(w, r)
			})
		}},
		Config: []string{"receive.denyCurrentBranch=updateInstead", "receive.denyNonFastForwards=true",
			"receive.denyDeletes=true"},
		PreReceive: func(ctx context.Context, rc *fs_tools.GitReceive) error {
			d, _, err := b.Draft(rc.Request)
			if err != nil {
				return err
			}
			if changes, err := d.Status(ctx); err != nil {
				return err
			} else if len(changes) > 0 {
				return errors.New("the draft has changes not committed (in the editor): commit or discard them first")
			}
			if err := b.checkPush(ctx, rc, d.repo.branch()); err != nil {
				return err
			}
			return b.checkSignatures(ctx, rc)
		},
	}
}

// absPath is p absolute (p itself when it cannot be made so).
func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}
