package devices

import (
	"context"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
)

var (
	live = discovery.Device{ID: "live", Name: "MPC Live", Host: "mpc-live.local"}
	one  = discovery.Device{ID: "one", Name: "MPC One", Host: "mpc-one.local"}
	xse  = discovery.Device{ID: "xse", Name: "MPC X SE", Host: "mpc-x-se.local"}
)

func TestPair(t *testing.T) {
	a := test.NewTempApp(t)
	s := New(context.Background(), a)
	s.update([]discovery.Device{live, xse}, nil)
	assertOthers(t, s, live, xse)

	// The Pair button pairs, and the first device paired is active.
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))
	assertPaired(t, s, live)
	assertOthers(t, s, xse)
	assertActive(t, s, live.ID)

	// Later ones aren't.
	s.pair(xse)
	assertPaired(t, s, live, xse)
	assertActive(t, s, live.ID)

	test.Tap(findButton(t, s.content, lang.L("Make active")))
	assertActive(t, s, xse.ID)

	// Restarted, it remembers them, listed while they're off.
	s = New(context.Background(), a)
	assertPaired(t, s, live, xse)
	assertActive(t, s, xse.ID)
	assertOthers(t, s)
}

func TestForget(t *testing.T) {
	a := test.NewTempApp(t)
	s := New(context.Background(), a)
	s.update([]discovery.Device{one, xse}, nil)
	s.pair(one)
	s.pair(xse)

	// Each paired device has its own Forget button; the second is xse's.
	test.Tap(findButtons(t, s.content, lang.L("Forget"))[1])
	assertPaired(t, s, one)
	assertActive(t, s, one.ID)
	assertOthers(t, s, xse)

	// Forgetting the active device leaves none active.
	s.forget(one.ID)
	assertPaired(t, s)
	assertActive(t, s, "")

	s = New(context.Background(), a)
	assertPaired(t, s)
	assertActive(t, s, "")
}

func TestFoundStayListed(t *testing.T) {
	a := test.NewTempApp(t)
	s := New(context.Background(), a)
	s.update([]discovery.Device{xse, live}, nil)
	// A later search, e.g. on the next visit, that misses them keeps them.
	s.update([]discovery.Device{one}, nil)
	assertOthers(t, s, live, one, xse)
}

func TestPairedRenamed(t *testing.T) {
	a := test.NewTempApp(t)
	s := New(context.Background(), a)
	s.pair(xse)

	renamed := discovery.Device{ID: xse.ID, Name: "Studio", Host: "studio.local"}
	s.update([]discovery.Device{renamed}, nil)
	assertPaired(t, s, renamed)
	assertOthers(t, s)

	s = New(context.Background(), a)
	assertPaired(t, s, renamed)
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

func findButton(t *testing.T, in fyne.CanvasObject, label string) *widget.Button {
	t.Helper()
	for _, o := range test.LaidOutObjects(in) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return b
		}
	}
	t.Fatalf("no %q button", label)
	return nil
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
