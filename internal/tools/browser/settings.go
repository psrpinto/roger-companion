package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// systemFilesKey is the preference that shows the MPC's system files, not
// just its storage and drives.
const systemFilesKey = "browser.systemFiles"

// systemFiles says whether the MPC's system files show.
func systemFiles() bool {
	return fyne.CurrentApp().Preferences().Bool(systemFilesKey)
}

// Settings returns the Browser's section of Settings.
func Settings(a fyne.App) fyne.CanvasObject {
	check := widget.NewCheck(lang.L("Show the MPC's system files"), nil)
	check.SetChecked(a.Preferences().Bool(systemFilesKey))
	check.OnChanged = func(on bool) { a.Preferences().SetBool(systemFilesKey, on) }
	note := widget.NewLabel(lang.L("The Browser shows only the MPC's internal storage and the drives plugged into it. With this on, it shows everything on the MPC, hidden files included. Changing or deleting system files can stop your MPC from working."))
	note.Wrapping = fyne.TextWrapWord
	return container.NewVBox(check, note)
}
