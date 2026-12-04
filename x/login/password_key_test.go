package login

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

// A request of an access key does not change a password, whatever the user
// sends: its own pages and events of the login, out of the permissions.
func TestChangePasswordByKey(t *testing.T) {
	b := &Builder{}
	r := httptest.NewRequest("POST", "/auth/do-change-password", nil)
	r = r.WithContext(context.WithValue(r.Context(), keyAuthenticatedKey{}, true))
	if err := b.ChangePassword(&UserPass{}, false, r, "", "a new password", "a new password", ""); !errors.Is(err, ErrPasswordByKey) {
		t.Errorf("by a key: %v, want ErrPasswordByKey", err)
	}
	// its form: 403, not a panic
	w := httptest.NewRecorder()
	r = httptest.NewRequest("POST", "/auth/do-change-password", nil)
	r = r.WithContext(context.WithValue(context.WithValue(r.Context(), keyAuthenticatedKey{}, true), UserKey, &UserPass{}))
	b.doFormChangePassword(w, r)
	if w.Code != 403 {
		t.Errorf("its form by a key: %d, want 403", w.Code)
	}
}
