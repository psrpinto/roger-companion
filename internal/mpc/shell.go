package mpc

import (
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/ssh"
)

// term is the terminal type shells are told they run in: the terminal widget
// emulates an xterm with 256 colours.
const term = "xterm-256color"

// Shell is a shell running on an MPC, in a terminal.
type Shell struct {
	session *ssh.Session
	// In is the shell's input. Out is its output, its errors included, since
	// it runs in a terminal.
	In  io.WriteCloser
	Out io.Reader
}

// Shell starts a shell on the MPC, in a terminal rows high and cols wide.
func (c *Client) Shell(rows, cols int) (*Shell, error) {
	session, err := c.ssh.NewSession()
	if err != nil {
		return nil, fmt.Errorf("couldn't open a session: %w", err)
	}
	sh := &Shell{session: session}
	if sh.In, err = session.StdinPipe(); err == nil {
		sh.Out, err = session.StdoutPipe()
	}
	if err == nil {
		modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
		err = session.RequestPty(term, rows, cols, modes)
	}
	if err == nil {
		err = session.Shell()
	}
	if err != nil {
		session.Close()
		return nil, fmt.Errorf("couldn't start a shell: %w", err)
	}
	return sh, nil
}

// Resize tells the shell its terminal is now rows high and cols wide.
func (s *Shell) Resize(rows, cols int) error {
	return s.session.WindowChange(rows, cols)
}

// Wait waits for the shell to end. It returns nil when the shell exited,
// whatever its exit status, and an error when the connection ended it.
func (s *Shell) Wait() error {
	err := s.session.Wait()
	if exit := (*ssh.ExitError)(nil); err == nil || errors.As(err, &exit) {
		return nil
	}
	return err
}

// Close ends the shell.
func (s *Shell) Close() error {
	return s.session.Close()
}
