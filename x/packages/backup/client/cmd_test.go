package client

import (
	"bytes"
	"context"
	"strings"
	"testing"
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
