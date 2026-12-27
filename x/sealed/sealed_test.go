package sealed

import (
	"errors"
	"strings"
	"testing"
)

func ring(t *testing.T, keys ...string) *Keyring {
	t.Helper()
	r, err := Parse(strings.Join(keys, ":"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSealOpen(t *testing.T) {
	r := ring(t, NewKey())
	s, err := r.Seal("entry:1:Authorization", []byte("Bearer xyz"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s, "xyz") || !IsSealed(s) {
		t.Fatalf("sealed: %s", s)
	}
	if p, err := r.Open("entry:1:Authorization", s); err != nil || string(p) != "Bearer xyz" {
		t.Fatalf("open: %q %v", p, err)
	}
	// another place (aad): refused
	if _, err := r.Open("entry:2:Authorization", s); !errors.Is(err, ErrInvalid) {
		t.Fatalf("other aad: %v", err)
	}
	// changed: refused
	b := []byte(s)
	b[len(b)-2] ^= 1
	if _, err := r.Open("entry:1:Authorization", string(b)); err == nil {
		t.Fatal("changed text opened")
	}
	// two seals of the same differ (nonce)
	s2, _ := r.Seal("entry:1:Authorization", []byte("Bearer xyz"))
	if s == s2 {
		t.Fatal("same sealed text twice")
	}
}

func TestNoKey(t *testing.T) {
	r := ring(t)
	if _, err := r.Seal("a", []byte("x")); !errors.Is(err, ErrNoKey) {
		t.Fatalf("seal: %v", err)
	}
	var nilRing *Keyring
	if _, err := nilRing.Open("a", "s1.00000000.AA"); !errors.Is(err, ErrNoKey) {
		t.Fatalf("open: %v", err)
	}
}

func TestRotation(t *testing.T) {
	old, cur := NewKey(), NewKey()
	s, _ := ring(t, old).Seal("x", []byte("secret"))
	r := ring(t, cur, old)
	if !r.Stale(s) {
		t.Fatal("old key not stale")
	}
	n, err := r.Reseal("x", s)
	if err != nil || r.Stale(n) || n == s {
		t.Fatalf("reseal: %v %v", n, err)
	}
	if p, _ := ring(t, cur).Open("x", n); string(p) != "secret" {
		t.Fatal("resealed not opened by the new key alone")
	}
	if again, _ := r.Reseal("x", n); again != n {
		t.Fatal("resealed twice")
	}
	if _, err := ring(t, cur).Open("x", s); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("rotated out: %v", err)
	}
}

func TestParse(t *testing.T) {
	for _, bad := range []string{"short", "AAAA", "!!!"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	k := NewKey()
	r := ring(t, k+"=", k) // padded and repeated: one key
	if len(r.keys) != 1 {
		t.Fatalf("keys: %d", len(r.keys))
	}
	if IsSealed("plain") || IsSealed("s1.short.x") {
		t.Fatal("not sealed taken as sealed")
	}
}

func TestRunKeyIfAsked(t *testing.T) {
	if h, _ := RunKeyIfAsked([]string{"app", "secrets", "reseal"}); h {
		t.Fatal("reseal taken")
	}
	if h, _ := RunKeyIfAsked([]string{"app"}); h {
		t.Fatal("no command taken")
	}
}
