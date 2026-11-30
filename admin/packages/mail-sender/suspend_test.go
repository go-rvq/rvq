package mail_sender

import (
	"errors"
	"testing"
)

// Suspended, a message is not sent by the senders of the settings.
func TestSuspend(t *testing.T) {
	t.Setenv(SMTPOverrideEnv, "")
	Suspend(true)
	defer Suspend(false)
	c := &MailSender{}
	c.SMTP.Server, c.SMTP.Port, c.SMTP.FromMail, c.SMTP.User, c.SMTP.Password = "smtp.example.test", 25, "a@example.test", "u", "p"
	err := c.SendByMethod("SMTP", Message().To("b@example.test").Subject("s").Body("x"))
	if !errors.Is(err, ErrSuspended) {
		t.Errorf("suspended: %v", err)
	}
}
