// Package mpc reaches an MPC over the network.
package mpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

var (
	// ErrSSHOff means the MPC refused the connection: its SSH server runs
	// only while the Developer Panel is on.
	ErrSSHOff = errors.New("SSH is off")
	// ErrNeedsKey means the MPC's SSH server accepts only keys, so someone
	// turned off the Developer Panel's passwordless login.
	ErrNeedsKey = errors.New("SSH accepts only keys")
)

// timeout is how long CheckSSH waits for the MPC.
const timeout = 5 * time.Second

// CheckSSH logs in to host over SSH as root, the way the Developer Panel
// allows, and logs out again. It runs nothing.
func CheckSSH(ctx context.Context, host string) error {
	return checkSSH(ctx, net.JoinHostPort(host, "22"))
}

func checkSSH(ctx context.Context, addr string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		if refused(err) {
			return ErrSSHOff
		}
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	config := &ssh.ClientConfig{
		User: "root",
		// x/crypto/ssh tries the "none" method first, which the Developer
		// Panel's AuthenticationMethods none accepts. It moves on to this
		// only if the server refuses it and offers keys.
		Auth: []ssh.AuthMethod{ssh.PublicKeysCallback(func() ([]ssh.Signer, error) {
			return nil, ErrNeedsKey
		})},
		// Nothing is sent or run, so the host key isn't checked. MPCs seem
		// to share host keys, which change with the firmware, so checking
		// them is left to the features that send something.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("SSH didn't answer: %w", ctx.Err())
		}
		if errors.Is(err, ErrNeedsKey) {
			return ErrNeedsKey
		}
		return err
	}
	return ssh.NewClient(c, chans, reqs).Close()
}
