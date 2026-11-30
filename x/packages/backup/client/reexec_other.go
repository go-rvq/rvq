//go:build !unix

package client

import "fmt"

// reexec: this system cannot replace the process — run again by hand.
func reexec(u *Updated) error {
	return fmt.Errorf("updated to the binary of the state (%s): run the command again", u.Path)
}
