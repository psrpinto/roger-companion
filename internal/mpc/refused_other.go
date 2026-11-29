//go:build !windows

package mpc

import (
	"errors"
	"syscall"
)

// refused says whether a dial failed because nothing listens on the port.
func refused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED)
}
