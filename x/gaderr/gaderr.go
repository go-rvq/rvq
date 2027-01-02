// Package gaderr tells what a gad script says on purpose, by `throw
// error("…")`, from an error of the script itself.
package gaderr

import (
	"errors"

	"github.com/gad-lang/gad"
)

// Thrown is the message of err when a script threw it — `throw error("…")`,
// or `throw "…"` —, in a function that it called too. An error of the run
// (TypeError, ZeroDivisionError, a call refused…) is none.
func Thrown(err error) (msg string, ok bool) {
	var e *gad.Error
	if !errors.As(err, &e) {
		return "", false
	}
	// the error of a call (ErrCall) has the one thrown in it as its cause
	for e.Name == errCall {
		var cause *gad.Error
		if e.Cause == nil || !errors.As(e.Cause, &cause) || cause == e {
			return "", false
		}
		e = cause
	}
	if (e.Name != "" && e.Name != errError) || e.Message == "" {
		return "", false
	}
	return e.Message, true
}

const (
	// errCall is the name of the error of a call
	errCall = "ErrCall"
	// errError is the name of an `error("…")`
	errError = "error"
)
