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
}
