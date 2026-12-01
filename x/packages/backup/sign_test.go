package backup

import (
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A binary signed is taken by a key trusted only: of its sum and its
// platform — another binary, another platform, another key, none trusted,
// refused —; a second key's line kept beside the first, the same key's
// replaced.
func TestSignature(t *testing.T) {
	privText, pubText, err := GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	priv, err := ParsePrivateKey(privText + "\n")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := ParsePublicKeys(pubText)
	if err != nil || len(keys) != 1 || !keys[0].Equal(priv.Public()) {
		t.Fatalf("the public key: %v %v", keys, err)
	}
	sum := Sum{1, 2, 3}
	sig := AddSignature(nil, priv, sum, "linux/amd64", 100)
	if issued, err := VerifySignature(sig, keys, sum, "linux/amd64"); err != nil || issued != 100 {
		t.Errorf("signed: %d %v", issued, err)
	}
	// the time is signed: another one in the line, refused
	forged := []byte(strings.Replace(string(sig), " 100 ", " 200 ", 1))
	verr := func(sig []byte, keys []ed25519.PublicKey, sum Sum, platform string) error {
		_, err := VerifySignature(sig, keys, sum, platform)
		return err
	}
	for name, err := range map[string]error{
		"another binary":   verr(sig, keys, Sum{9}, "linux/amd64"),
		"another platform": verr(sig, keys, sum, "windows/amd64"),
		"another time":     verr(forged, keys, sum, "linux/amd64"),
		"none trusted":     verr(sig, nil, sum, "linux/amd64"),
		"garbage":          verr([]byte("ed25519 x 1 y\nnothing\n"), keys, sum, "linux/amd64"),
	} {
		if !errors.Is(err, ErrNotSigned) {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, otherPub, _ := GenerateSigningKey()
	other, _ := ParsePublicKeys(otherPub)
	if err := verr(sig, other, sum, "linux/amd64"); !errors.Is(err, ErrNotSigned) {
		t.Errorf("another key: %v", err)
	}

	// a second key beside; the first signing again, its line replaced
	otherPrivText, _, _ := GenerateSigningKey()
	otherPriv, _ := ParsePrivateKey(otherPrivText)
	sig = AddSignature(sig, otherPriv, sum, "linux/amd64", 300)
	sig = AddSignature(sig, priv, sum, "linux/amd64", 150)
	if n := strings.Count(string(sig), "\n"); n != 2 {
		t.Errorf("%d lines:\n%s", n, sig)
	}
	if issued, err := VerifySignature(sig, []ed25519.PublicKey{otherPriv.Public().(ed25519.PublicKey)}, sum, "linux/amd64"); err != nil || issued != 300 {
		t.Errorf("the second key: %d %v", issued, err)
	}
	// both trusted: the latest
	if issued, _ := VerifySignature(sig, []ed25519.PublicKey{keys[0], otherPriv.Public().(ed25519.PublicKey)}, sum, "linux/amd64"); issued != 300 {
		t.Errorf("both: %d", issued)
	}

	// a private key others may read, refused
	p := filepath.Join(t.TempDir(), "key")
	os.WriteFile(p, []byte(privText), 0o644)
	if _, err := ReadPrivateKey(p); err == nil && !modesIgnored() {
		t.Error("a key read by others taken")
	}
	os.Chmod(p, 0o600)
	if k, err := ReadPrivateKey(p); err != nil || !k.Equal(priv) {
		t.Errorf("the key: %v", err)
	}
	if _, err := ParsePublicKeys("abc"); err == nil {
		t.Error("not a key, taken")
	}
}
