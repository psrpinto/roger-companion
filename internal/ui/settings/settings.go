// Package settings is the Settings view: updates, the release notes,
// permissions and information about the app.
package settings

import (
	"image/color"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// NewView returns the Settings view. permissions is the Permissions section,
// or nil on systems that ask for none. back leaves the view.
func NewView(a fyne.App, updates *Updates, permissions fyne.CanvasObject, back func()) fyne.CanvasObject {
	sections := []section{{lang.L("Updates"), theme.DownloadIcon(), updates.View()}}
	if permissions != nil {
		sections = append(sections, section{lang.L("Permissions"), theme.VisibilityIcon(), permissions})
	}
	sections = append(sections, section{lang.L("About"), theme.InfoIcon(), aboutView(a)})
	content := container.NewStack()
	selected := widget.ListItemID(-1)
	nav := widget.NewList(
		func() int { return len(sections) },
		func() fyne.CanvasObject {
			// Inset the row so the icon isn't at the edge of the highlight.
			inset := layout.NewCustomPaddedLayout(0, 0, theme.Padding(), 0)
			return container.New(inset, container.NewHBox(widget.NewIcon(nil), widget.NewLabel("")))
		},
		func(i widget.ListItemID, row fyne.CanvasObject) {
			objects := row.(*fyne.Container).Objects[0].(*fyne.Container).Objects
			icon, label := objects[0].(*widget.Icon), objects[1].(*widget.Label)
			// The selected section is drawn in bold, in the accent.
			label.TextStyle.Bold = i == selected
			if i == selected {
				icon.SetResource(theme.NewPrimaryThemedResource(sections[i].icon))
				label.Importance = widget.HighImportance
			} else {
				icon.SetResource(sections[i].icon)
				label.Importance = widget.MediumImportance
			}
			label.SetText(sections[i].name)
		},
	)
	nav.HideSeparators = true
	nav.OnSelected = func(i widget.ListItemID) {
		previous := selected
		selected = i
		nav.RefreshItem(previous)
		nav.RefreshItem(i)
		content.Objects = []fyne.CanvasObject{container.NewVScroll(container.NewPadded(sections[i].view))}
		content.Refresh()
	}
	nav.Select(0)

	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(180, 0))
	sidebar := container.NewBorder(nil, nil, nil, widget.NewSeparator(), container.NewStack(width, container.New(layout.NewCustomPaddedLayout(0, 0, theme.Padding(), theme.Padding()), nav)))
	return container.NewBorder(viewHeader(lang.L("Settings"), back), nil, sidebar, nil, content)
}

// section is a part of Settings, listed in its sidebar.
type section struct {
	name string
	icon fyne.Resource
	view fyne.CanvasObject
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
