package devices

import (
	"context"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/mpc"
)

var (
	live = discovery.Device{ID: "live", Name: "MPC Live", Host: "mpc-live.local"}
	one  = discovery.Device{ID: "one", Name: "MPC One", Host: "mpc-one.local"}
	xse  = discovery.Device{ID: "xse", Name: "MPC X SE", Host: "mpc-x-se.local"}
)

func TestPair(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{live, xse}, nil)
	assertOthers(t, s, live, xse)

	// Pair checks the device, and pairs it only once the app could log in.
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))
	assertLabel(t, s.othersBox, lang.L("Pairing…"))
	assertPaired(t, s)
	h.checks <- nil
	h.runUI()

	// The first device paired is active, and the app connects to it.
	assertPaired(t, s, live)
	assertOthers(t, s, xse)
	assertActive(t, s, live.ID)
	c := h.connected(live.Host)
	h.assertStatus(live.Name, mpc.Connecting)
	assertLabel(t, s.pairedBox, lang.L("Connecting…"))
	c.update(mpc.Connected, nil)
	h.runUI()
	h.assertStatus(live.Name, mpc.Connected)
	assertLabel(t, s.pairedBox, lang.L("Connected"))

	// Later ones aren't active.
	s.pair(xse)
	assertPaired(t, s, live, xse)
	assertActive(t, s, live.ID)
	assertLabel(t, s.pairedBox, lang.L("Paired"))

	// Making another active connects to it instead.
	test.Tap(findButton(t, s.content, lang.L("Make active")))
	assertActive(t, s, xse.ID)
	if c.ctx.Err() == nil {
		t.Error("still connected to the device that was active")
	}
	h.connected(xse.Host)
	h.assertStatus(xse.Name, mpc.Connecting)

	// Restarted, it remembers them, listed while they're off, and connects
	// to the active one.
	s = h.screen()
	assertPaired(t, s, live, xse)
	assertActive(t, s, xse.ID)
	assertOthers(t, s)
	h.connected(xse.Host)
}

func TestConnectionState(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	c := h.connected(xse.Host)

	for _, tt := range []struct {
		err  error
		want string
	}{
		{mpc.ErrSSHOff, "the Developer Panel is off"},
		{mpc.ErrNeedsKey, "it only accepts SSH keys"},
		{context.DeadlineExceeded, "not reachable"},
	} {
		c.update(mpc.Disconnected, tt.err)
		h.runUI()
		assertLabel(t, s.pairedBox, lang.L("Not connected: {{.Reason}}", map[string]any{"Reason": lang.L(tt.want)}))
		h.assertStatus(xse.Name, mpc.Disconnected)
	}
}

func TestForget(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{one, xse}, nil)
	s.pair(one)
	c := h.connected(one.Host)
	s.pair(xse)

	// Each paired device has its own Forget button; the second is xse's.
	test.Tap(findButtons(t, s.content, lang.L("Forget"))[1])
	assertPaired(t, s, one)
	assertActive(t, s, one.ID)
	assertOthers(t, s, xse)

	// Forgetting the active device leaves none active, and disconnects.
	s.forget(one.ID)
	assertPaired(t, s)
	assertActive(t, s, "")
	if c.ctx.Err() == nil {
		t.Error("still connected to the device forgotten")
	}
	h.assertStatus("", mpc.Disconnected)

	s = h.screen()
	assertPaired(t, s)
	assertActive(t, s, "")
}

func TestFoundStayListed(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse, live}, nil)
	// A later search, e.g. on the next visit, that misses them keeps them.
	s.update([]discovery.Device{one}, nil)
	assertOthers(t, s, live, one, xse)
}

func TestPairedRenamed(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	h.connected(xse.Host)

	// A new name and host: the app connects to the new host.
	renamed := discovery.Device{ID: xse.ID, Name: "Studio", Host: "studio.local"}
	s.update([]discovery.Device{renamed}, nil)
	assertPaired(t, s, renamed)
	assertOthers(t, s)
	h.connected(renamed.Host)
	h.assertStatus(renamed.Name, mpc.Connecting)

	s = h.screen()
	assertPaired(t, s, renamed)
}

// harness replaces the screen's checks, connections and UI updates with ones
// the test drives.
type harness struct {
	t   *testing.T
	ctx context.Context
	app fyne.App
	// checks answers pairing's checks.
	checks chan error
	// conns receives each connection the screen starts.
	conns chan fakeConn
	// ui receives the updates to run on the UI goroutine.
	ui chan func()
	// status is the last thing onStatus was told.
	status struct {
		name  string
		state mpc.State
	}
}

// fakeConn is a connection the screen started.
type fakeConn struct {
	ctx    context.Context
	host   string
	update func(mpc.State, error)
}

func newHarness(t *testing.T) *harness {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	h := &harness{t: t, ctx: ctx, app: test.NewTempApp(t), checks: make(chan error), conns: make(chan fakeConn, 8), ui: make(chan func(), 8)}
	oldCheck, oldConnect, oldDo := check, connect, do
	t.Cleanup(func() { check, connect, do = oldCheck, oldConnect, oldDo })
	check = func(ctx context.Context, string string) error {
		select {
		case err := <-h.checks:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	connect = func(ctx context.Context, host string, update func(mpc.State, error)) {
		h.conns <- fakeConn{ctx, host, update}
	}
	do = func(f func()) { h.ui <- f }
	return h
}

// screen returns a new screen, shown, as if the app was launched again.
func (h *harness) screen() *Screen {
	s := New(h.ctx, h.app, func(name string, state mpc.State) {
		h.status.name, h.status.state = name, state
	})
	s.visit = h.ctx
	s.checkEvery = time.Millisecond
	return s
}

// runUI runs the next update on the UI goroutine.
func (h *harness) runUI() {
	h.t.Helper()
	select {
	case f := <-h.ui:
		f()
	case <-time.After(time.Second):
		h.t.Fatal("no update")
	}
}

// connected returns the connection the screen started, which must be to
// host.
func (h *harness) connected(host string) fakeConn {
	h.t.Helper()
	select {
	case c := <-h.conns:
		if c.host != host {
			h.t.Fatalf("connected to %q, want %q", c.host, host)
		}
		return c
	case <-time.After(time.Second):
		h.t.Fatalf("not connected to %q", host)
		return fakeConn{}
	}
}

func (h *harness) assertStatus(name string, state mpc.State) {
	h.t.Helper()
	if h.status.name != name || h.status.state != state {
		h.t.Fatalf("status = %q %d, want %q %d", h.status.name, h.status.state, name, state)
	}
}

func assertPaired(t *testing.T, s *Screen, want ...discovery.Device) {
	t.Helper()
	if !slices.Equal(s.paired, want) {
		t.Fatalf("paired = %+v, want %+v", s.paired, want)
	}
}

func assertOthers(t *testing.T, s *Screen, want ...discovery.Device) {
	t.Helper()
	if got := s.others(); !slices.Equal(got, want) {
		t.Fatalf("others = %+v, want %+v", got, want)
	}
}

func assertActive(t *testing.T, s *Screen, want string) {
	t.Helper()
	if s.active != want {
		t.Fatalf("active = %q, want %q", s.active, want)
	}
}

func assertLabel(t *testing.T, in fyne.CanvasObject, text string) {
	t.Helper()
	if !hasLabel(in, text) {
		t.Fatalf("%q not shown", text)
	}
}

func hasLabel(in fyne.CanvasObject, text string) bool {
	for _, o := range test.LaidOutObjects(in) {
		if l, ok := o.(*widget.Label); ok && l.Text == text {
			return true
		}
	}
	return false
}

func findButton(t *testing.T, in fyne.CanvasObject, label string) *widget.Button {
	t.Helper()
	buttons := findButtons(t, in, label)
	if len(buttons) == 0 {
		t.Fatalf("no %q button", label)
	}
	return buttons[0]
}

func findButtons(t *testing.T, in fyne.CanvasObject, label string) []*widget.Button {
	t.Helper()
	var found []*widget.Button
	for _, o := range test.LaidOutObjects(in) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			found = append(found, b)
		}
	}
	return found
}
