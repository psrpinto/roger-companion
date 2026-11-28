// Package settings is the Settings view: updates, the release notes and
// information about the app.
package settings

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// NewView returns the Settings view. back leaves it.
func NewView(a fyne.App, updates *Updates, back func()) fyne.CanvasObject {
	sections := container.NewVBox(
		widget.NewCard(lang.L("Updates"), "", updates.View()),
		widget.NewCard(lang.L("About"), "", aboutView(a)),
	)
	return container.NewBorder(viewHeader(lang.L("Settings"), back), nil, nil, nil, container.NewVScroll(sections))
}

// viewHeader is the top of a view: a back button and the view's name.
func viewHeader(name string, back func()) fyne.CanvasObject {
	backButton := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), back)
	backButton.Importance = widget.LowImportance
	heading := widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	heading.SizeName = theme.SizeNameSubHeadingText
	return container.NewHBox(backButton, heading)
}

// aboutView shows the version, the build, the licence and the source.
func aboutView(a fyne.App) fyne.CanvasObject {
	meta := a.Metadata()
	repo := "https://github.com/" + meta.Custom["Repo"]
	rows := []fyne.CanvasObject{key(lang.L("Version")), widget.NewLabel(meta.Version)}
	if meta.Release {
		commit := meta.Custom["Commit"]
		rows = append(rows,
			key(lang.L("Commit")), link(commit[:min(len(commit), 7)], repo+"/commit/"+commit),
			key(lang.L("Built")), widget.NewLabel(meta.Custom["Date"]),
		)
	} else {
		rows = append(rows, key(lang.L("Build")), widget.NewLabel(lang.L("Development")))
	}
	rows = append(rows,
		key(lang.L("Licence")), link("GPL-3.0", repo+"/blob/main/LICENSE"),
		key(lang.L("Source")), link(repo, repo),
	)
	return container.New(layout.NewFormLayout(), rows...)
}

func key(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
}

func link(text, address string) fyne.CanvasObject {
	u, err := url.Parse(address)
	if err != nil {
		return widget.NewLabel(text)
	}
	return widget.NewHyperlink(text, u)
}
