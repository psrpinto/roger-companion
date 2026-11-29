package mpc

import (
	"errors"

	"golang.org/x/sys/windows"
)

// refused says whether a dial failed because nothing listens on the port.
func refused(err error) bool {
	return errors.Is(err, windows.WSAECONNREFUSED)
}
