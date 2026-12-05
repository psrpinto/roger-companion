// Package dialogs shows Fyne's dialogs so that Esc dismisses them, and gives
// them buttons the keyboard can reach, neither of which Fyne's do on their
// own.
package dialogs

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

// open are the dialogs shown and not yet closed, the last on top, and rows
// the buttons SetButtons gave them. They're only used on the UI goroutine.
var (
	open []dialog.Dialog
	rows = map[dialog.Dialog][]*Button{}
)

// Show shows d. Until it closes, DismissTop can dismiss it, and TypedKey
// passes it the window's keys.
func Show(d dialog.Dialog) {
	open = append(open, d)
	d.SetOnClosed(func() {
		open = slices.DeleteFunc(open, func(o dialog.Dialog) bool { return o == d })
		delete(rows, d)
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

// TypedKey handles a key that reached c, the window's canvas, because nothing
// in it has the focus, and reports whether it did. While a dialog shows, Esc
// dismisses it, and Left and Right give the focus to the last or the first of
// its buttons, as if the focus were just past them.
func TypedKey(c fyne.Canvas, e *fyne.KeyEvent) bool {
	if len(open) == 0 {
		return false
	}
	row := rows[open[len(open)-1]]
	switch e.Name {
	case fyne.KeyEscape:
		return DismissTop()
	case fyne.KeyLeft:
		focusFrom(c, row, len(row)-1, -1)
	case fyne.KeyRight:
		focusFrom(c, row, 0, 1)
	default:
		return false
	}
	return true
}

// focusFrom gives the focus, in c, to the first enabled button of row from
// the one at i, in the direction step.
func focusFrom(c fyne.Canvas, row []*Button, i, step int) {
	for ; i >= 0 && i < len(row); i += step {
		if !row[i].Disabled() {
			c.Focus(row[i])
			return
		}
	}
}
