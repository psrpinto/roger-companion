package permissions

import (
	"testing"

	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/permission"
)

func TestNotNowFinishes(t *testing.T) {
	a := test.NewTempApp(t)
	if got := Needed(a); got != permission.LocalNetworkNeeded {
		t.Fatalf("Needed before the wizard = %v, want %v", got, permission.LocalNetworkNeeded)
	}
	done := false
	w := NewWizard(a, func() { done = true })
	test.Tap(findButton(t, w, lang.L("Not now")))
	if !done {
		t.Error("Not now didn't leave the wizard")
	}
	if Needed(a) {
		t.Error("Needed after Not now = true, want false")
	}
	if a.Preferences().Bool(requestedKey) {
		t.Error("Not now asked for local network access")
	}
	w.Stop() // Stopping twice is fine.
}

func TestStatusDoesNotCheckBeforeRequest(t *testing.T) {
	a := test.NewTempApp(t)
	s := NewStatus(a, func() {})
	s.Refresh()
	if got, want := s.state.Text, lang.L("Not set up"); got != want {
		t.Errorf("status = %q, want %q", got, want)
	}
}

func findButton(t *testing.T, w *Wizard, label string) *widget.Button {
	t.Helper()
	for _, o := range test.LaidOutObjects(w.View()) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return b
		}
	}
	t.Fatalf("no %q button", label)
	return nil
}
