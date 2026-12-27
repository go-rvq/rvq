// Package sealed keeps secrets of the database — a password, a token, a
// header of a request — encrypted by a key of the application's
// configuration (RVQ_SECRETS_KEY, in the env of app.yml), never by one in
// the database itself: a copy of the database (a dump, a backup) without the
// configuration reads none of them.
//
// A secret is sealed with AES-256-GCM by the first key, and bound to where it
// is kept (its AAD: a record's id and field, say), so it cannot be moved to
// another record and read there. The sealed text names its key (the first
// bytes of the key's SHA-256), so the keys rotate: a new key first, the old
// ones after it — read still, never used to seal —, and Reseal moves each
// secret to the new key (Stale tells which).
//
// With no key a secret is never sealed nor opened (ErrNoKey): there is no
// default key, a key written in the source would seal nothing.
package sealed

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/go-rvq/rvq/x/osenv"
)

// EnvKey is the variable of the keys: keys of 32 bytes in base64 (standard
// or URL, padded or not), the one that seals first, the old ones after it,
// separated by ":" (as a list in the env of app.yml is joined) or ",".
const EnvKey = "RVQ_SECRETS_KEY"

// KeySize is the size of a key: AES-256.
const KeySize = 32

const prefix = "s1."

var (
	// ErrNoKey: no key configured (RVQ_SECRETS_KEY).
	ErrNoKey = errors.New("sealed: no key (set " + EnvKey + " in the env of app.yml)")
	// ErrUnknownKey: sealed by a key not configured (rotated out).
	ErrUnknownKey = errors.New("sealed: sealed by a key not configured")
	// ErrInvalid: not a sealed text, or changed, or of another place (AAD).
	ErrInvalid = errors.New("sealed: invalid sealed text")
)

type key struct {
	id   string
	aead cipher.AEAD
}

// Keyring holds the keys: the first seals, every one opens.
type Keyring struct {
	keys []key
}

// New is a keyring of keys, the first the one that seals. A key not of
// KeySize bytes: an error.
func New(keys ...[]byte) (*Keyring, error) {
	r := &Keyring{}
	seen := map[string]bool{}
	for i, k := range keys {
		if len(k) != KeySize {
			return nil, fmt.Errorf("sealed: key %d has %d bytes, want %d", i+1, len(k), KeySize)
		}
		block, err := aes.NewCipher(k)
		if err != nil {
			return nil, fmt.Errorf("sealed: key %d: %w", i+1, err)
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, fmt.Errorf("sealed: key %d: %w", i+1, err)
		}
		sum := sha256.Sum256(k)
		id := hex.EncodeToString(sum[:4])
		if seen[id] {
			continue
		}
		seen[id] = true
		r.keys = append(r.keys, key{id: id, aead: aead})
	}
	return r, nil
}

// Parse is a keyring of the keys of s, as EnvKey holds them. Empty: a
// keyring with no key (it seals nothing: ErrNoKey).
func Parse(s string) (*Keyring, error) {
	var keys [][]byte
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ':' || r == ',' || r == ' ' || r == '\n' }) {
		k, err := decodeKey(f)
		if err != nil {
			return nil, fmt.Errorf("sealed: key %d of %s: %w", len(keys)+1, EnvKey, err)
		}
		keys = append(keys, k)
	}
	return New(keys...)
}

func decodeKey(s string) ([]byte, error) {
	s = strings.TrimRight(s, "=")
	if k, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return k, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

var (
	envOnce sync.Once
	envRing *Keyring
	envErr  error
)

// FromEnv is the keyring of EnvKey, read once. Not set: a keyring with no
// key.
func FromEnv() (*Keyring, error) {
	envOnce.Do(func() {
		envRing, envErr = Parse(osenv.Get(EnvKey,
			"Keys that encrypt the secrets kept in the database (32 bytes, base64): the first encrypts, the old ones after it, separated by ':', still decrypt", ""))
	})
	return envRing, envErr
}

// NewKey is a new random key, in base64 URL (as EnvKey takes it).
func NewKey() string {
	k := make([]byte, KeySize)
	if _, err := rand.Read(k); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(k)
}

// Ready: it has a key (it seals).
func (r *Keyring) Ready() bool { return r != nil && len(r.keys) > 0 }

// Seal is plain sealed by the first key, bound to aad (where it is kept).
func (r *Keyring) Seal(aad string, plain []byte) (string, error) {
	if !r.Ready() {
		return "", ErrNoKey
	}
	k := r.keys[0]
	nonce := make([]byte, k.aead.NonceSize(), k.aead.NonceSize()+len(plain)+k.aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := k.aead.Seal(nonce, nonce, plain, []byte(aad))
	return prefix + k.id + "." + base64.RawURLEncoding.EncodeToString(out), nil
}

// Open is the plain text of sealed, sealed bound to aad.
func (r *Keyring) Open(aad, sealed string) ([]byte, error) {
	if !r.Ready() {
		return nil, ErrNoKey
	}
	id, body, ok := split(sealed)
	if !ok {
		return nil, ErrInvalid
	}
	for _, k := range r.keys {
		if k.id != id {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(body)
		if err != nil || len(raw) < k.aead.NonceSize() {
			return nil, ErrInvalid
		}
		plain, err := k.aead.Open(nil, raw[:k.aead.NonceSize()], raw[k.aead.NonceSize():], []byte(aad))
		if err != nil {
			return nil, ErrInvalid
		}
		return plain, nil
	}
	return nil, ErrUnknownKey
}

// Stale: sealed by a key that is not the first (Reseal moves it to it).
func (r *Keyring) Stale(sealed string) bool {
	id, _, ok := split(sealed)
	return ok && r.Ready() && id != r.keys[0].id
}

// Reseal is sealed sealed again by the first key; sealed by it already,
// sealed as it is.
func (r *Keyring) Reseal(aad, sealed string) (string, error) {
	plain, err := r.Open(aad, sealed)
	if err != nil {
		return "", err
	}
	if !r.Stale(sealed) {
		return sealed, nil
	}
	return r.Seal(aad, plain)
}

// IsSealed: s is a sealed text (of any key).
func IsSealed(s string) bool {
	_, _, ok := split(s)
	return ok
}

func split(s string) (id, body string, ok bool) {
	rest, ok := strings.CutPrefix(s, prefix)
	if !ok {
		return "", "", false
	}
	id, body, ok = strings.Cut(rest, ".")
	return id, body, ok && len(id) == 8 && body != ""
}

// RunKeyIfAsked runs `app secrets key` when args (os.Args) ask it — before
// the application boots: a new key, alone on the standard output (no log
// of the boot with it). Handled, and the exit code.
func RunKeyIfAsked(args []string) (handled bool, code int) {
	if len(args) != 3 || args[1] != "secrets" || args[2] != "key" {
		return false, 0
	}
	fmt.Println(NewKey())
	return true, 0
}
