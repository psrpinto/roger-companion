package mpc

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// change is a call to Connect's update.
type change struct {
	state  State
	client *Client
	err    error
}

func TestConnectReconnects(t *testing.T) {
	drop := make(chan struct{})
	addr := serveWith(t, &ssh.ServerConfig{NoClientAuth: true}, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		go drain(chans)
		<-drop
	})
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	client := expect(t, changes, Connected, nil)
	// Dropping the first connection lets the next one stay.
	drop <- struct{}{}
	expect(t, changes, Disconnected, errClosed)
	select {
	case <-client.Done():
	default:
		t.Fatal("the dropped login isn't done")
	}
	expect(t, changes, Connected, nil)
	close(drop)
}

func TestConnectSSHOff(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	expect(t, changes, Disconnected, ErrSSHOff)
	// It keeps trying.
	expect(t, changes, Disconnected, ErrSSHOff)
}

func TestConnectSSHTurnedOff(t *testing.T) {
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	// Turning off the Developer Panel stops the SSH server from accepting
	// connections, but the one open stays, and answers keepalives.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(hostKey(t))
	loggedIn := make(chan struct{}, 1)
	serveOn(l, config, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		go drain(chans)
		loggedIn <- struct{}{}
		<-stop
	})
	changes := start(t, l.Addr().String())
	expect(t, changes, Connecting, nil)
	expect(t, changes, Connected, nil)
	<-loggedIn
	l.Close()
	expect(t, changes, Disconnected, ErrSSHOff)
}

func TestConnectNoAnswer(t *testing.T) {
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	// A server that never answers keepalives, like an MPC that lost power.
	addr := serveWith(t, &ssh.ServerConfig{NoClientAuth: true}, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go drain(chans)
		go func() {
			for range reqs {
			}
		}()
		<-stop
	})
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	expect(t, changes, Connected, nil)
	expect(t, changes, Disconnected, errNoAnswer)
}

func TestConnectStops(t *testing.T) {
	addr := serve(t, &ssh.ServerConfig{NoClientAuth: true})
	ctx, cancel := context.WithCancel(context.Background())
	changes := make(chan change, 16)
	done := make(chan struct{})
	go func() {
		connect(ctx, addr, fast, func(s State, c *Client, err error) { changes <- change{s, c, err} })
		close(done)
	}()
	expect(t, changes, Connecting, nil)
	expect(t, changes, Connected, nil)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("still connected")
	}
	if len(changes) != 0 {
		t.Fatalf("reported %+v after it was stopped", <-changes)
	}
}

// fast is a timing short enough for tests.
var fast = timing{retry: 50 * time.Millisecond, keepalive: 50 * time.Millisecond, answer: 50 * time.Millisecond}

// start connects to addr until the test ends, and returns the changes it
// reports.
func start(t *testing.T, addr string) <-chan change {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	changes := make(chan change, 16)
	go connect(ctx, addr, fast, func(s State, c *Client, err error) {
		select {
		case changes <- change{s, c, err}:
		case <-ctx.Done():
		}
	})
	return changes
}

// expect waits for the next change, which must be state with err, and returns
// its client.
func expect(t *testing.T, changes <-chan change, state State, err error) *Client {
	t.Helper()
	select {
	case c := <-changes:
		if c.state != state || !errors.Is(c.err, err) || (err == nil) != (c.err == nil) {
			t.Fatalf("got state %d (%v), want %d (%v)", c.state, c.err, state, err)
		}
		if (c.client != nil) != (state == Connected) {
			t.Fatalf("state %d came with client %v", c.state, c.client)
		}
		return c.client
	case <-time.After(2 * time.Second):
		t.Fatalf("no state %d", state)
		return nil
	}
}

func drain(chans <-chan ssh.NewChannel) {
	for ch := range chans {
		_ = ch.Reject(ssh.Prohibited, "")
	}
}
