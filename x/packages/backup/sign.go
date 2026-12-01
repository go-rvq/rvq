package backup

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
)

// The signature of a binary: a client updates itself to the binary of a
// state only when it is signed by a key the client trusts — a key of who
// builds the application, never of the server (one that took the server
// would sign what it wished). The signature is the file beside the binary,
// <binary>.sig (AppSource takes it with the binary): a line per key,
//
//	ed25519 <public key> <signature>
//
// both base64url, the signature of SignedMessage(the sum of the binary,
// its platform).
const SigSuffix = ".sig"

// sigPrefix opens a line of a signature file.
const sigPrefix = "ed25519"

// ErrNotSigned is a binary with no signature of a key trusted.
var ErrNotSigned = errors.New("backup: the binary is not signed by a key trusted")

// SignedMessage is what is signed of a binary: its sum and its platform
// (GOOS/GOARCH) — a binary signed for one platform is not taken for
// another —, under a name of its own (a signature of this is of nothing
// else).
func SignedMessage(sum Sum, platform string) []byte {
	return []byte("rvq-backup-binary-v1\n" + sum.String() + "\n" + platform + "\n")
}

// GenerateSigningKey is a new key: its private key (the seed, base64url —
// kept by who builds, never on the server) and its public key (base64url —
// what the clients trust).
func GenerateSigningKey() (private, public string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(priv.Seed()), enc.EncodeToString(pub), nil
}

// ParsePrivateKey is the private key of its text (the seed, base64url; the
// spaces around it aside).
func ParsePrivateKey(s string) (ed25519.PrivateKey, error) {
	seed, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("backup: not a private key of a signature (the seed, base64url)")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// ReadPrivateKey is the private key of the file p — refused when others may
// read it (its mode not 0600 or stricter, where the system has modes).
func ReadPrivateKey(p string) (ed25519.PrivateKey, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if fi.Mode().Perm()&0o077 != 0 && !modesIgnored() {
		return nil, fmt.Errorf("backup: the key %s may be read by others (%v): chmod 600", p, fi.Mode().Perm())
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return ParsePrivateKey(string(b))
}

// ParsePublicKeys are the public keys of s (base64url), separated by
// commas or spaces.
func ParsePublicKeys(s string) (keys []ed25519.PublicKey, err error) {
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		k, err := base64.RawURLEncoding.DecodeString(f)
		if err != nil || len(k) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("backup: %q is not a public key of a signature", f)
		}
		keys = append(keys, ed25519.PublicKey(k))
	}
	return
}

// SignatureLine is the line of the signature of the binary of sum, of the
// platform, by priv.
func SignatureLine(priv ed25519.PrivateKey, sum Sum, platform string) string {
	enc := base64.RawURLEncoding
	return sigPrefix + " " + enc.EncodeToString(priv.Public().(ed25519.PublicKey)) + " " +
		enc.EncodeToString(ed25519.Sign(priv, SignedMessage(sum, platform)))
}

// AddSignature puts the line of priv in the signature file sig: the line of
// another key kept, the one of the same key replaced.
func AddSignature(sig []byte, priv ed25519.PrivateKey, sum Sum, platform string) []byte {
	pub := base64.RawURLEncoding.EncodeToString(priv.Public().(ed25519.PublicKey))
	var out bytes.Buffer
	sc := bufio.NewScanner(bytes.NewReader(sig))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 3 && f[0] == sigPrefix && f[1] == pub {
			continue
		}
		if len(f) > 0 {
			out.WriteString(strings.Join(f, " ") + "\n")
		}
	}
	out.WriteString(SignatureLine(priv, sum, platform) + "\n")
	return out.Bytes()
}

// VerifySignature says sig (a signature file) has the signature of the
// binary of sum, of the platform, by one of the keys trusted: nil, or
// ErrNotSigned (no key trusted: none).
func VerifySignature(sig []byte, trusted []ed25519.PublicKey, sum Sum, platform string) error {
	if len(trusted) == 0 {
		return fmt.Errorf("%w (none trusted)", ErrNotSigned)
	}
	msg := SignedMessage(sum, platform)
	sc := bufio.NewScanner(bytes.NewReader(sig))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 3 || f[0] != sigPrefix {
			continue
		}
		pub, err1 := base64.RawURLEncoding.DecodeString(f[1])
		s, err2 := base64.RawURLEncoding.DecodeString(f[2])
		if err1 != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || len(s) != ed25519.SignatureSize {
			continue
		}
		for _, k := range trusted {
			if bytes.Equal(k, pub) && ed25519.Verify(k, msg, s) {
				return nil
			}
		}
	}
	return ErrNotSigned
}

// modesIgnored says the system has no modes of Unix (the file's mode says
// nothing of who may read it).
func modesIgnored() bool { return runtime.GOOS == "windows" }
