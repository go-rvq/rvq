package client

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// The command: the base by --from or BACKUP_URL, the key by BACKUP_KEY only
// (no flag of it); not `backup pull`, not handled.
func TestRunPull(t *testing.T) {
	var out, errOut bytes.Buffer
	t.Setenv("BACKUP_URL", "")
	t.Setenv("BACKUP_KEY", "")
	if err := RunPull(context.Background(), "app", nil, &out, &errOut); err == nil || !strings.Contains(err.Error(), "BACKUP_URL") {
		t.Errorf("no base: %v", err)
	}
	if err := RunPull(context.Background(), "app", []string{"--from", "https://x.test/b"}, &out, &errOut); err == nil ||
		!strings.Contains(err.Error(), "BACKUP_KEY") {
		t.Errorf("no key: %v", err)
	}
	if err := RunPull(context.Background(), "app", []string{"--key", "rk_1"}, &out, &errOut); err == nil {
		t.Error("the key as a flag: taken")
	}
	if handled, _ := RunIfAsked([]string{"app", "backup", "other"}); handled {
		t.Error("not a command of the client: handled")
	}
	if handled, _ := RunIfAsked([]string{"app", "serve"}); handled {
		t.Error("another command: handled")
	}
}

// keygen makes the key in a file of its own (0600; never over one there)
// and says the public one; sign writes <binary>.sig, the signature that
// key's public one takes.
func TestRunKeygenSign(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "sign.key")
	var out, errOut bytes.Buffer
	if err := RunKeygen(context.Background(), "app", []string{"--out", key}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(key); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the key: %v %v", fi, err)
	}
	pub := strings.TrimSpace(out.String()[strings.LastIndex(out.String(), ": ")+2:])
	if err := RunKeygen(context.Background(), "app", []string{"--out", key}, &out, &errOut); err == nil {
		t.Error("a key made over another")
	}
	bin := filepath.Join(dir, "app")
	os.WriteFile(bin, []byte("the program"), 0o755)
	if err := RunSign(context.Background(), "app", []string{"--key", key, "--platform", "linux/arm64", bin}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile(bin + backup.SigSuffix)
	if err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(bin)
	sum, _ := backup.SumFile(nil, bin, fi)
	keys, err := backup.ParsePublicKeys(pub)
	if err != nil {
		t.Fatal(err)
	}
	if issued, err := backup.VerifySignature(sig, keys, sum, "linux/arm64"); err != nil || time.Since(time.Unix(issued, 0)) > time.Minute {
		t.Errorf("the signature: %d %v", issued, err)
	}
	if _, err := backup.VerifySignature(sig, keys, sum, "linux/amd64"); err == nil {
		t.Error("taken for another platform")
	}
}
