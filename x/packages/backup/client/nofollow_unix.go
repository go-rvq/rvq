//go:build unix

package client

import "syscall"

// syscallNoFollow opens a file refusing a link at it.
const syscallNoFollow = syscall.O_NOFOLLOW
