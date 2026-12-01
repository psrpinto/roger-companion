package mpc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Kit.xpj"), []byte("kit"), 0o644); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	addr := serveWith(t, &ssh.ServerConfig{NoClientAuth: true}, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		go serveSFTP(t, chans)
		<-stop
	})
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	client := expect(t, changes, Connected, nil)

	files, err := client.Files()
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	entries, err := files.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "Kit.xpj" {
		t.Fatalf("listed %v, want Kit.xpj", entries)
	}
}

// serveSFTP serves SFTP, from this computer's files, on each session that
// asks for it.
func serveSFTP(t *testing.T, chans <-chan ssh.NewChannel) {
	for nc := range chans {
		if nc.ChannelType() != "session" {
			_ = nc.Reject(ssh.UnknownChannelType, "")
			continue
		}
		ch, reqs, err := nc.Accept()
		if err != nil {
			continue
		}
		go func() {
			for req := range reqs {
				var subsystem struct{ Name string }
				ok := req.Type == "subsystem" && ssh.Unmarshal(req.Payload, &subsystem) == nil && subsystem.Name == "sftp"
				if req.WantReply {
					_ = req.Reply(ok, nil)
				}
				if !ok {
					continue
				}
				server, err := sftp.NewServer(ch)
				if err != nil {
					t.Error(err)
					return
				}
				go func() {
					_ = server.Serve()
					server.Close()
				}()
			}
		}()
	}
}
