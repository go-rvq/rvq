package mail_sender

import (
	"errors"
	"sync/atomic"
)

// ErrSuspended is the error of a message not sent: the sending suspended
// (Suspend) — a copy of the application in standby.
var ErrSuspended = errors.New("mail sending suspended (standby): not sent")

var suspended atomic.Bool

// Suspend stops (on) or lets again the sending by the senders of the
// settings: a copy of the application in standby sends nothing out (the
// local server of the development, SMTPOverride, still takes them). The
// messages are recorded all the same, as not sent.
func Suspend(on bool) { suspended.Store(on) }

// Suspended says the sending is suspended (Suspend).
func Suspended() bool { return suspended.Load() }
