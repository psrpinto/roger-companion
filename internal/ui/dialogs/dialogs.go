// Package dialogs shows Fyne's dialogs so that Esc dismisses them, which
// Fyne's don't do on their own.
package dialogs

import (
	"slices"

	"fyne.io/fyne/v2/dialog"
)

// open are the dialogs shown and not yet closed, the last on top. It's only
// used on the UI goroutine.
var open []dialog.Dialog

// Show shows d. Until it closes, DismissTop can dismiss it.
func Show(d dialog.Dialog) {
	open = append(open, d)
	d.SetOnClosed(func() {
		open = slices.DeleteFunc(open, func(o dialog.Dialog) bool { return o == d })
	})
	d.Show()
}

// DismissTop dismisses the dialog on top, as its Cancel button would, and
// reports whether there was one. The window calls it when Esc is pressed.
func DismissTop() bool {
	if len(open) == 0 {
		return false
	}
	open[len(open)-1].Dismiss()
	return true
}
