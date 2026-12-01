package client

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// AppSource is the source of the state whose binary the client takes
// (backup.AppSource, registered as "app").
const AppSource = "app"

// TrustedKeys are the public keys (base64url, separated by commas) whose
// signature of a binary the client takes when it updates itself — of who
// builds the application, never of the server. Set as the program is
// built (go build -ldflags "-X github.com/go-rvq/rvq/x/packages/backup/client.TrustedKeys=…"),
// or by the program before RunIfAsked; none: the client updates itself to
// no binary.
var TrustedKeys string

// trusted are the keys of o (Options.TrustedKeys), else of TrustedKeys.
func (o Options) trusted() ([]ed25519.PublicKey, error) {
	if o.TrustedKeys != nil {
		return o.TrustedKeys, nil
	}
	return backup.ParsePublicKeys(TrustedKeys)
}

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
	// the binary is run: only over TLS (or on this machine), only the one of
	// the source of the application
	if p.base.Scheme != "https" && !local(p.base.Hostname()) {
		return nil, errors.New("backup client: the program is updated over https only (the binary is run)")
	}
	rel := m.Header.Meta[AppSource+".binary"]
	src := AppSource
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
	keys, err := p.o.trusted()
	if err != nil {
		return nil, err
	}
	exe := p.o.Executable
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return nil, err
		}
	}
	exe, err = filepath.EvalSymlinks(exe)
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
	// signed by a key this program trusts, before it is brought; issued
	// after this program (its own signature beside it: none, no floor)
	sig, issued, err := p.verifySignature(ctx, m, src, e, keys)
	if err != nil {
		return nil, err
	}
	if own := ownIssued(exe, fi, keys); issued <= own {
		return nil, fmt.Errorf("backup client: the binary of the state was issued %s, this program %s: an older one refused (a rollback)",
			time.Unix(issued, 0).UTC().Format(time.RFC3339), time.Unix(own, 0).UTC().Format(time.RFC3339))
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
	// its signature beside it first: the floor of the next update
	if err := writeFileAtomic(exe+backup.SigSuffix, sig); err != nil {
		os.Remove(part)
		return nil, err
	}
	_ = os.Chmod(exe+backup.SigSuffix, 0o644)
	if err := os.Rename(part, exe); err != nil {
		os.Remove(part)
		return nil, err
	}
	return &Updated{Path: exe, Sum: e.Sum.String()}, nil
}

// verifySignature says the binary e of the state m (of the source src) is
// signed by one of keys: its signature (the "<source>.signature" of the
// state, a small file) brought and checked — of its sum and its platform —,
// and when it was issued.
func (p *puller) verifySignature(ctx context.Context, m *backup.Manifest, src string, e backup.Entry, keys []ed25519.PublicKey) ([]byte, int64, error) {
	if len(keys) == 0 {
		return nil, 0, errors.New("backup client: this program trusts no key of a signature (built without TrustedKeys): it updates itself to no binary")
	}
	rel := m.Header.Meta[src+".signature"]
	if rel == "" {
		return nil, 0, fmt.Errorf("backup client: the binary of the state is not signed (no %s beside it): not taken", backup.SigSuffix)
	}
	se, ok := m.Find(rel)
	if !ok || se.Type != backup.TypeFile || se.Size > 64<<10 || !safePath(rel) {
		return nil, 0, fmt.Errorf("backup client: the signature of the binary %q: not a file of the state", rel)
	}
	part := filepath.Join(p.root, Dir, "tmp", se.Sum.String()+".part")
	defer os.Remove(part)
	if _, err := p.downloadTo(ctx, se, part); err != nil {
		return nil, 0, fmt.Errorf("backup client: the signature of the binary: %w", err)
	}
	sig, err := os.ReadFile(part)
	if err != nil {
		return nil, 0, err
	}
	issued, err := backup.VerifySignature(sig, keys, e.Sum, m.Header.Meta[src+".platform"])
	if err != nil {
		return nil, 0, fmt.Errorf("backup client: the binary of the state: %w: not taken", err)
	}
	p.o.Log("the binary of the state is signed by a key trusted (issued %s)", time.Unix(issued, 0).UTC().Format(time.RFC3339))
	return sig, issued, nil
}

// ownIssued is when the program exe (fi) was issued: its signature beside it
// (<exe>.sig) of its sum, of this platform, by one of keys — 0 when it has
// none (no floor: any binary signed is newer).
func ownIssued(exe string, fi os.FileInfo, keys []ed25519.PublicKey) int64 {
	sig, err := os.ReadFile(exe + backup.SigSuffix)
	if err != nil {
		return 0
	}
	sum, err := backup.SumFile(nil, exe, fi)
	if err != nil {
		return 0
	}
	issued, err := backup.VerifySignature(sig, keys, sum, runtime.GOOS+"/"+runtime.GOARCH)
	if err != nil {
		return 0
	}
	return issued
}
