package mpc

import (
	"fmt"

	"github.com/pkg/sftp"
)

// Files opens an SFTP session on the login, for reaching the MPC's files. It
// needs nothing turned on: SFTP runs inside the SSH login, and the MPC's SSH
// server serves it whenever the Developer Panel is on. The session ends with
// the login, or once it's closed.
func (c *Client) Files() (*sftp.Client, error) {
	// Concurrent writes keep uploads fast. A failed upload may leave holes in
	// the file, but a failed copy removes the file it was writing anyway.
	files, err := sftp.NewClient(c.ssh, sftp.UseConcurrentWrites(true))
	if err != nil {
		return nil, fmt.Errorf("couldn't open an SFTP session: %w", err)
	}
	return files, nil
}
