package dialogs

import (
	"testing"

	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestDismissTop(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	answered := 0
	first := dialog.NewConfirm("First", "", func(ok bool) {
		if ok {
			t.Error("Esc confirmed the first dialog")
		}
		answered++
	}, w)
	Show(first)
	Show(dialog.NewInformation("Second", "", w))

	if !DismissTop() || w.Canvas().Overlays().List() == nil || len(w.Canvas().Overlays().List()) != 1 {
		t.Fatal("the second dialog isn't the only one dismissed")
	}
	if !DismissTop() || answered != 1 || w.Canvas().Overlays().Top() != nil {
		t.Fatal("the first dialog isn't dismissed as cancelled")
	}
	if DismissTop() {
		t.Error("DismissTop reports a dialog with none open")
	}
}
