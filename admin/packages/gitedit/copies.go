package gitedit

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// The copies of files of a base (Builder.Base) in a draft: each one copied
// is noted with the hash of its original then (NoteCopy), and the next
// commit says so — a trailer of each,
//
//	Copied-From: common/page.gad@3b18e512dba79e4c8300dd08aeb37f8e728b8dad
//
// its path and the git hash of the original's blob —. A copy whose original
// is no more that blob is outdated: the IDE marks it (CopyMark), and a host
// may tell it in its validation (CopiedFrom).

// TrailerCopiedFrom is the trailer of a copy of a file of the base.
const TrailerCopiedFrom = "Copied-From"

// copiesFile holds the copies of the draft not committed, "path@hash" a
// line.
const copiesFile = "rvq-copies"

// BlobHash is git's hash of a blob of data (git hash-object).
func BlobHash(data []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(data))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// NoteCopy notes that the file path of the draft was copied from an
// original of the blob hash: a Copied-From of its next commit.
func (d *Draft) NoteCopy(path, hash string) error {
	if path == "" || hash == "" || strings.ContainsAny(path, "\n@") {
		return nil
	}
	f, err := os.OpenFile(filepath.Join(d.Dir, ".git", copiesFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(path + "@" + hash + "\n")
	return err
}

// Copies are the copies of the draft not committed (NoteCopy): of each
// path, the hash of its original — the last copy's.
func (d *Draft) Copies() map[string]string {
	b, _ := os.ReadFile(filepath.Join(d.Dir, ".git", copiesFile))
	return parseCopies(string(b))
}

// clearCopies forgets the copies: a commit said them.
func (d *Draft) clearCopies() { _ = os.Remove(filepath.Join(d.Dir, ".git", copiesFile)) }

// copyTrailers are the Copied-From of the copies of d, by path.
func (d *Draft) copyTrailers() []string {
	copies := d.Copies()
	paths := make([]string, 0, len(copies))
	for p := range copies {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = TrailerCopiedFrom + ": " + p + "@" + copies[p]
	}
	return out
}

// parseCopies are the "path@hash" of lines (the last of a path); a line
// that is not one, left out.
func parseCopies(lines string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(lines, "\n") {
		l = strings.TrimSpace(l)
		i := strings.LastIndex(l, "@")
		if i <= 0 || i == len(l)-1 {
			continue
		}
		out[l[:i]] = l[i+1:]
	}
	return out
}

// CopiedFrom are the originals of the copies of the repository at dir, by
// its history: of each path, the hash of its original at the newest commit
// that says one (Copied-From). None of a repository with none.
func CopiedFrom(ctx context.Context, dir string) (map[string]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "log", "--format=%(trailers:key="+TrailerCopiedFrom+",valueonly)")
	cmd.Env = cleanGitEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	// newest first: the first of a path is its last copy
	return parseCopiesInOrder(string(out)), nil
}

// parseCopiesInOrder is parseCopies keeping the first of a path.
func parseCopiesInOrder(lines string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(lines, "\n") {
		l = strings.TrimSpace(l)
		i := strings.LastIndex(l, "@")
		if i <= 0 || i == len(l)-1 {
			continue
		}
		if _, ok := out[l[:i]]; !ok {
			out[l[:i]] = l[i+1:]
		}
	}
	return out
}

// cleanGitEnv is the environment but git's own variables (GIT_*): under a
// hook they are another repository's.
func cleanGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return env
}

// CopyMark is the mark of a file of the draft d over one of base (the
// IDE's Base.Mark): "outdated" when its original — the hash of its copy
// not committed, else of its history's — is no more the base's file; ""
// when it is, or nothing says what it was copied from.
func CopyMark(d *Draft, base fs.FS) func(name string) string {
	return func(name string) string {
		hash := d.Copies()[name]
		if hash == "" {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			copied, err := CopiedFrom(ctx, d.Dir)
			if err != nil {
				return ""
			}
			hash = copied[name]
		}
		if hash == "" {
			return ""
		}
		data, err := fs.ReadFile(base, name)
		if err != nil || BlobHash(data) == hash {
			return ""
		}
		return "outdated"
	}
}
