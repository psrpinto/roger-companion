// Package view holds what the app's views share.
package view

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Header is the top of a view: a back button and the view's name.
func Header(name string, back func()) fyne.CanvasObject {
	backButton := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), back)
	backButton.Importance = widget.LowImportance
	heading := widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	heading.SizeName = theme.SizeNameSubHeadingText
	return container.NewHBox(backButton, heading)
}
