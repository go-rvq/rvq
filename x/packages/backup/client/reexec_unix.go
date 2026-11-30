//go:build unix

package client

import (
	"os"
	"syscall"
)

// reexec runs the program u again, in this process: the same arguments,
// UpdatedEnv set.
func reexec(u *Updated) error {
	return syscall.Exec(u.Path, os.Args, append(os.Environ(), UpdatedEnv+"="+u.Sum))
}
