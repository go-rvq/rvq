package gitedit

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	fs_tools "github.com/go-rvq/rvq/admin/packages/fs-tools"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/x/perm"
)

// An editor by key (go-rvq/rvq#28): one editor, a repository of each record
// of the application — the templates of each publication, say —, the key
// of the record its pages' segment (<Path>/{repo}/…, PageURL) and its git's
// (GitRepo "name/{key...}", KeyOf). RepoOf makes it; ActionsOf says what the
// user may do on it (its role on the record, not a policy of the page). The
// sharings and the public previews of its drafts are of the repository of
// the key (their repo "<Name>/<key>"). No releases, no defaults.

// repoParam is the wildcard of the key of the repository in the pages of
// an editor by key (<Path>/{repo}).
const repoParam = "repo"

// ActionRead is seeing the files of a repository by key (ActionsOf): the
// @get of an editor of its own.
const ActionRead = "Read"

// ErrNoRepo is the error of a request of an editor by key with no key, or
// a key RepoOf makes nothing of.
var ErrNoRepo = errors.New("gitedit: no such repository")

// Keyed says whether the editor is by key (RepoOf set).
func (b *Builder) Keyed() bool { return b.RepoOf != nil }

type repoKeyCtx struct{}

type draftUserCtx struct{}

// withRepoKey is r with the key of its repository (git: KeyOf of its key).
func withRepoKey(r *http.Request, key string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), repoKeyCtx{}, key))
}

// repoKey is the key of the repository of r: of its page ({repo}), or of
// its git; "" of an editor of its own.
func (b *Builder) repoKey(r *http.Request) string {
	if !b.Keyed() {
		return ""
	}
	if k := r.PathValue(repoParam); k != "" {
		return k
	}
	k, _ := r.Context().Value(repoKeyCtx{}).(string)
	return k
}

// RepoKey is the key of the repository of r (an editor by key), "" none.
func (b *Builder) RepoKey(r *http.Request) string { return b.repoKey(r) }

// repo is the repository of r: the editor's, or the one of its key
// (RepoOf).
func (b *Builder) repo(r *http.Request) (*Repo, error) {
	if !b.Keyed() {
		if b.Repo == nil {
			return nil, ErrNoRepo
		}
		return b.Repo, nil
	}
	k := b.repoKey(r)
	if k == "" {
		return nil, ErrNoRepo
	}
	repo, err := b.RepoOf(r, k)
	if err != nil {
		return nil, err
	}
	if repo == nil {
		return nil, ErrNoRepo
	}
	return repo, nil
}

// repoName is the repository of r in the records of the editor (the
// sharings, the public previews): its Name, of a key "<Name>/<key>".
func (b *Builder) repoName(r *http.Request) string {
	if k := b.repoKey(r); k != "" {
		return b.Name + "/" + k
	}
	return b.Name
}

type repoNameCtx struct{}

// repoCtx is the context of r with the repository it reaches, of the
// records of the editor (the sharings, the public previews: nameOf).
func (b *Builder) repoCtx(r *http.Request) context.Context {
	return context.WithValue(r.Context(), repoNameCtx{}, b.repoName(r))
}

// nameOf is the repository of ctx in the records of the editor (repoCtx):
// its Name when it says none.
func (b *Builder) nameOf(ctx context.Context) string {
	if n, _ := ctx.Value(repoNameCtx{}).(string); n != "" {
		return n
	}
	return b.Name
}

// keyOfRepoName is the key of the repository name of a record ("" of the
// editor's own).
func (b *Builder) keyOfRepoName(name string) string {
	k, _ := strings.CutPrefix(name, b.Name+"/")
	if k == name {
		return ""
	}
	return k
}

// actionsAllowed says, of an editor by key with ActionsOf, whether r may do
// action on the repository of its key (decided true); of another, decided
// false — the page's permissions say.
func (b *Builder) actionsAllowed(r *http.Request, action string) (allowed, decided bool) {
	if !b.Keyed() || b.ActionsOf == nil {
		return false, false
	}
	k := b.repoKey(r)
	if k == "" {
		return false, true
	}
	return slices.Contains(b.ActionsOf(r, k), action), true
}

// opActions are the actions of the operations on the files (ActionsOf).
var opActions = map[IdeOp]string{
	IdeRead: ActionRead, IdeCreate: ActionCreate, IdeEdit: ActionEdit, IdeRename: ActionRename,
	IdeMove: ActionMove, IdeDelete: ActionDelete, IdeImport: ActionImport, IdeCommits: ActionViewCommits,
}

// pageURL is the full path p of the page of the editor (with {repo}) for
// r: its key in it.
func (b *Builder) pageURL(r *http.Request, p string) string {
	if k := b.repoKey(r); k != "" {
		return strings.Replace(p, "{"+repoParam+"}", k, 1)
	}
	return p
}

// PageURL is the page of the editor of the repository of key (an editor by
// key): the draft of whoever opens it.
func (b *Builder) PageURL(key string) string {
	return strings.Replace(b.page.Page().FullPath(), "{"+repoParam+"}", key, 1)
}

// KeyEditorURL is the editor — the IDE alone — of the repository of key.
func (b *Builder) KeyEditorURL(key string) string { return b.PageURL(key) + "/editor" }

// gitKeys are the repository and the user of the key of a repository by
// git of an editor by key: of the drafts' (user, "<key>/<user>"), the last
// segment the user; the rest, its key by KeyOf.
func (b *Builder) gitKeys(r *http.Request, user bool) (repo, owner string, ok bool) {
	k := fs_tools.GitRepoKey(r)
	if user {
		i := strings.LastIndex(k, "/")
		if i < 0 {
			return "", "", false
		}
		k, owner = k[:i], k[i+1:]
	}
	if b.KeyOf != nil {
		if k, ok = b.KeyOf(r, k); !ok {
			return "", "", false
		}
	}
	return k, owner, k != ""
}

// keyedGit is a middleware of a repository by git of an editor by key: the
// key of the repository (and the user of a draft's) in the request; not
// found when there is none.
func (b *Builder) keyedGit(user bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			repo, owner, ok := b.gitKeys(r, user)
			if !ok {
				http.NotFound(w, r)
				return
			}
			r = withRepoKey(r, repo)
			if user {
				r = r.WithContext(context.WithValue(r.Context(), draftUserCtx{}, owner))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// deniedGet says whether r may not see the page: of an editor by key with
// ActionsOf, ActionRead of the repository of its key; else @get of the
// page.
func (b *Builder) deniedGet(r *http.Request) bool {
	if ok, decided := b.actionsAllowed(r, ActionRead); decided {
		return !ok
	}
	ver := b.page.Page().ActionVerifier(r, presets.PermGet)
	return ver != nil && ver.Denied()
}

// verifier is ver, the verifier of action on the page, of an editor by key
// with ActionsOf: forced as ActionsOf says (an action of the page shown and
// done by the role on the record).
func (b *Builder) verifier(r *http.Request, action string, ver *perm.Verifier) *perm.Verifier {
	ok, decided := b.actionsAllowed(r, action)
	if !decided {
		return ver
	}
	if ver == nil {
		ver = perm.NewVerifier("", nil)
	}
	if ok {
		return ver.SetMode(perm.VerifierModeMustAllow)
	}
	return ver.SetMode(perm.VerifierModeMustDeny)
}

// RepoKeyOf is the key of the repository of ctx — the context of Validate,
// or of the request of Preview —, of an editor by key; "" none.
func RepoKeyOf(ctx context.Context) string {
	k, _ := ctx.Value(repoKeyCtx{}).(string)
	return k
}

// WithRepoKey is ctx with the key of a repository (RepoKeyOf): of a check
// the application runs itself, as Validate is given it.
func WithRepoKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, repoKeyCtx{}, key)
}
