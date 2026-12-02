package gitedit

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrSiteChangedFiles says the worktree has files changed out of git: they
// would be lost by the migration to releases (each named).
var ErrSiteChangedFiles = errors.New("gitedit: the site's files were changed out of git")

// Migration is what MigrateToReleases did: the repository made (bare), the
// release linked, where the worktree of before was kept (the way back:
// remove the link, move it back).
type Migration struct {
	GitDir  string
	Release string
	Kept    string
}

// MigrateToReleases makes the site of the worktree workTree (its repository
// a .git directory or a "gitdir:" file — a submodule's) served by releases:
// the repository cloned bare at gitDir, the release of its branch made in
// releasesDir, the worktree moved aside (workTree.pre-releases-<time>) and a
// link at its place to the release. Refused when the worktree has changes
// out of git (they would be lost; ErrSiteChangedFiles, the files named) or
// when workTree is a link already (migrated). On an error after the
// worktree was moved, it is moved back.
func MigrateToReleases(ctx context.Context, workTree, gitDir, releasesDir string, keep int) (*Migration, error) {
	if st, err := os.Lstat(workTree); err != nil {
		return nil, err
	} else if st.Mode()&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("gitedit: %s is a link already: migrated", workTree)
	}
	if _, err := os.Stat(gitDir); err == nil {
		return nil, fmt.Errorf("gitedit: %s exists: not made again", gitDir)
	}
	repo, err := OpenRepo(ctx, workTree, "")
	if err != nil {
		return nil, err
	}
	if err := repo.SiteClean(ctx); err != nil {
		if errors.Is(err, ErrSiteChanged) {
			out, _ := repo.site(ctx, "status", "--porcelain=v1", "--untracked-files=no", "--ignore-submodules")
			return nil, fmt.Errorf("%w (commit or discard them first):\n%s", ErrSiteChangedFiles, strings.TrimRight(out, "\n"))
		}
		return nil, err
	}
	head, err := repo.Head(ctx)
	if err != nil {
		return nil, err
	}
	if head == "" {
		return nil, ErrEmpty
	}

	// the repository, bare: its own objects, no remote
	src, err := filepath.Abs(repo.GitDir)
	if err != nil {
		return nil, err
	}
	dst, err := filepath.Abs(gitDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, err
	}
	if _, err := git(ctx, filepath.Dir(dst), "clone", "--quiet", "--bare", "--branch", repo.branch(), src, dst); err != nil {
		return nil, err
	}
	if _, err := git(ctx, filepath.Dir(dst), "--git-dir="+dst, "remote", "remove", "origin"); err != nil {
		return nil, err
	}

	kept := strings.TrimSuffix(workTree, string(filepath.Separator)) + ".pre-releases-" + time.Now().Format("20060102-150405")
	if err := os.Rename(workTree, kept); err != nil {
		return nil, err
	}
	rel := &Releases{GitDir: dst, Dir: releasesDir, Link: workTree, Keep: keep}
	id, err := rel.Publish(ctx, head)
	if err != nil {
		_ = os.Remove(workTree)
		if rerr := os.Rename(kept, workTree); rerr != nil {
			return nil, errors.Join(err, fmt.Errorf("gitedit: the worktree not moved back from %s: %w", kept, rerr))
		}
		return nil, err
	}
	return &Migration{GitDir: dst, Release: id, Kept: kept}, nil
}
