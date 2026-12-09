package perm

import (
	"net/http/httptest"
	"testing"
)

// A verifier forced: MustDeny denies though a policy allows, MustAllow
// allows though none does; with no builder, MustDeny still denies.
func TestVerifierForcedModes(t *testing.T) {
	b := New().AllowAll()
	r := httptest.NewRequest("GET", "/", nil)
	ver := func() *Verifier { return NewVerifier("m", b).Spawn().WithReq(r).On("x").Do("!a") }
	if ver().SetMode(VerifierModeMustDeny).Allowed() {
		t.Error("MustDeny allowed")
	}
	if !ver().SetMode(VerifierModeMustAllow).Allowed() {
		t.Error("MustAllow denied")
	}
	if NewVerifier("m", nil).SetMode(VerifierModeMustDeny).Allowed() {
		t.Error("MustDeny with no builder allowed")
	}
	if !NewVerifier("m", nil).Allowed() {
		t.Error("no builder denied")
	}
}
