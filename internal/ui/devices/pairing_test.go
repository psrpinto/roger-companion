package devices

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/mpc"
)

func TestPairingSteps(t *testing.T) {
	a := test.NewTempApp(t)
	var paired []discovery.Device
	p := NewPairing(context.Background(), a, xse, func(d discovery.Device) { paired = append(paired, d) })
	assertStep(t, p, lang.L("Pairing"))

	p.update(mpc.ErrSSHOff)
	assertStep(t, p, lang.L("Turn on the Developer Panel"))
	if p.problem.Visible() {
		t.Error("problem shown for the expected refusal")
	}

	// Another failure shows under the step, which stays.
	p.update(errors.New("no route to host"))
	assertStep(t, p, lang.L("Turn on the Developer Panel"))
	if !p.problem.Visible() {
		t.Error("problem not shown")
	}

	p.update(mpc.ErrNeedsKey)
	assertStep(t, p, lang.L("Can't connect"))
	if p.problem.Visible() {
		t.Error("old problem still shown")
	}
	if len(paired) != 0 {
		t.Fatal("paired before the app could log in")
	}

	p.update(nil)
	if len(paired) != 1 || paired[0] != xse {
		t.Fatalf("paired = %+v, want %+v", paired, xse)
	}
}

func TestPairingPolls(t *testing.T) {
	a := test.NewTempApp(t)
	done := make(chan discovery.Device, 1)
	p := NewPairing(context.Background(), a, xse, func(d discovery.Device) { done <- d })
	var calls atomic.Int32
	p.check = func(_ context.Context, host string) error {
		if host != xse.Host {
			t.Errorf("checked %q, want %q", host, xse.Host)
		}
		// The Developer Panel is turned on after the first check.
		if calls.Add(1) == 1 {
			return mpc.ErrSSHOff
		}
		return nil
	}
	p.Shown()
	select {
	case d := <-done:
		if d != xse {
			t.Fatalf("paired %+v", d)
		}
	case <-time.After(3 * checkInterval):
		t.Fatal("not paired")
	}
}

func TestPairingStopsWhenHidden(t *testing.T) {
	a := test.NewTempApp(t)
	p := NewPairing(context.Background(), a, xse, func(discovery.Device) { t.Error("paired after the view was left") })
	var calls atomic.Int32
	checked := make(chan struct{}, 1)
	p.check = func(context.Context, string) error {
		calls.Add(1)
		checked <- struct{}{}
		return mpc.ErrSSHOff
	}
	p.Shown()
	<-checked
	p.Hidden()
	time.Sleep(checkInterval + checkInterval/2)
	if n := calls.Load(); n != 1 {
		t.Fatalf("checked %d times, want 1", n)
	}
}

func assertStep(t *testing.T, p *Pairing, title string) {
	t.Helper()
	for _, o := range test.LaidOutObjects(p.View()) {
		if l, ok := o.(*widget.Label); ok && l.Text == title {
			return
		}
	}
	t.Fatalf("step %q not shown", title)
}
