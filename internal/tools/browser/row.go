package browser

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
)

const (
	// sizeWidth and modifiedWidth are the widths of the Size and Modified
	// columns. The name gets the rest.
	sizeWidth, modifiedWidth = 80, 140
	// dateFormat is how modification times show.
	dateFormat = "2006-01-02 15:04"
)

// columns lays out a row of a listing: an icon, the name, which takes the
// space left, then the size and modification time, in columns of fixed widths.
type columns struct{}

func (columns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	pad := theme.Padding()
	icon := theme.IconInlineSize()
	widths := []float32{icon, 0, sizeWidth, modifiedWidth}
	widths[1] = max(0, size.Width-icon-sizeWidth-modifiedWidth-3*pad)
	x := float32(0)
	for i, o := range objects {
		h := o.MinSize().Height
		if i == 0 {
			h = icon
		}
		o.Resize(fyne.NewSize(widths[i], h))
		o.Move(fyne.NewPos(x, (size.Height-h)/2))
		x += widths[i] + pad
	}
}

func (columns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	h := theme.IconInlineSize()
	for _, o := range objects {
		h = max(h, o.MinSize().Height)
	}
	pad := theme.Padding()
	return fyne.NewSize(theme.IconInlineSize()+sizeWidth+modifiedWidth+3*pad, h)
}

// header names the columns of a listing.
func header() fyne.CanvasObject {
	label := func(text string, align fyne.TextAlign) *widget.Label {
		l := widget.NewLabelWithStyle(text, align, fyne.TextStyle{Bold: true})
		l.Truncation = fyne.TextTruncateEllipsis
		return l
	}
	return container.New(columns{}, widget.NewIcon(nil), label(lang.L("Name"), fyne.TextAlignLeading),
		label(lang.L("Size"), fyne.TextAlignTrailing), label(lang.L("Modified"), fyne.TextAlignLeading))
}

// row is a file or folder in a listing. A tap selects it, and a second one
// soon after opens it, as in Fyne's file dialog. It can be dragged. It shows
// whether it's selected itself, since the pane keeps the selection rather
// than the list.
type row struct {
	widget.BaseWidget
	// background shows the row is selected. When the row below is selected
	// too, it reaches down over the gap between them, so rows selected
	// together show as one block, as in Finder and Explorer.
	background *canvas.Rectangle
	// joinBelow says the background reaches the row below.
	joinBelow            bool
	content              *fyne.Container
	icon                 *widget.Icon
	name, size, modified *widget.Label
	// id is the item shown. choose selects it, with the modifier keys held
	// down, and open opens it. menu, if set, shows its actions at a
	// position in the canvas. drag, if set, drags it, and dragEnd drops it.
	id         widget.ListItemID
	choose     func(widget.ListItemID, fyne.KeyModifier)
	open       func(widget.ListItemID)
	menu       func(widget.ListItemID, fyne.Position)
	drag       func(widget.ListItemID, *fyne.DragEvent)
	dragEnd    func()
	lastTapped time.Time
}

func newRow(choose func(widget.ListItemID, fyne.KeyModifier), open func(widget.ListItemID)) *row {
	r := &row{
		background: canvas.NewRectangle(color.Transparent),
		icon:       widget.NewIcon(nil),
		name:       widget.NewLabel(""),
		size:       widget.NewLabelWithStyle("", fyne.TextAlignTrailing, fyne.TextStyle{}),
		modified:   widget.NewLabel(""),
		choose:     choose,
		open:       open,
	}
	r.name.Truncation = fyne.TextTruncateEllipsis
	r.modified.Truncation = fyne.TextTruncateClip
	r.content = container.New(columns{}, r.icon, r.name, r.size, r.modified)
	r.ExtendBaseWidget(r)
	return r
}

func (r *row) CreateRenderer() fyne.WidgetRenderer {
	return &rowRenderer{r: r}
}

// set shows e, the item id, selected if selected is true. above and below
// say whether the rows above and below are selected, which the selection
// joins.
func (r *row) set(id widget.ListItemID, e files.Entry, selected, above, below bool) {
	if r.id != id {
		r.lastTapped = time.Time{}
	}
	r.id = id
	th := r.Theme()
	radius := th.Size(theme.SizeNameSelectionRadius)
	top, bottom := radius, radius
	if above {
		top = 0
	}
	if below {
		bottom = 0
	}
	r.background.TopLeftCornerRadius, r.background.TopRightCornerRadius = top, top
	r.background.BottomLeftCornerRadius, r.background.BottomRightCornerRadius = bottom, bottom
	r.background.FillColor = color.Transparent
	if selected {
		r.background.FillColor = th.Color(theme.ColorNameSelection, fyne.CurrentApp().Settings().ThemeVariant())
	}
	r.joinBelow = selected && below
	r.layoutBackground(r.Size())
	r.background.Refresh()
	if e.Dir() {
		r.icon.SetResource(theme.FolderIcon())
		r.size.SetText("")
	} else {
		r.icon.SetResource(theme.FileIcon())
		r.size.SetText(formatSize(e.Size))
	}
	r.name.SetText(e.Name)
	r.modified.SetText(e.Modified.Local().Format(dateFormat))
}

// layoutBackground sizes the background for a row of size size: down over
// the gap to the row below, if it joins it. A List puts the padding between
// its rows.
func (r *row) layoutBackground(size fyne.Size) {
	if r.joinBelow {
		size.Height += r.Theme().Size(theme.SizeNamePadding)
	}
	r.background.Resize(size)
}

// rowRenderer draws a row's background, which may reach beyond the row, under
// its content.
type rowRenderer struct {
	r *row
}

func (rr *rowRenderer) Layout(size fyne.Size) {
	rr.r.content.Resize(size)
	rr.r.layoutBackground(size)
}

func (rr *rowRenderer) MinSize() fyne.Size {
	return rr.r.content.MinSize()
}

func (rr *rowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{rr.r.background, rr.r.content}
}

func (rr *rowRenderer) Refresh() {
	rr.Layout(rr.r.Size())
	rr.r.background.Refresh()
	rr.r.content.Refresh()
}

func (rr *rowRenderer) Destroy() {}

func (r *row) Tapped(*fyne.PointEvent) {
	mods := keyModifiers()
	r.choose(r.id, mods)
	now := time.Now()
	// A second tap with a modifier key changes the selection again rather
	// than opening.
	if mods != 0 {
		now = time.Time{}
	} else if now.Sub(r.lastTapped) < fyne.CurrentApp().Driver().DoubleTapDelay() {
		r.open(r.id)
		now = time.Time{}
	}
	r.lastTapped = now
}

// TappedSecondary is a right-click, or a Control-click on macOS, which Fyne
// reports as one.
func (r *row) TappedSecondary(e *fyne.PointEvent) {
	// A tap after it doesn't open the item.
	r.lastTapped = time.Time{}
	if r.menu != nil {
		r.menu(r.id, e.AbsolutePosition)
	}
}

func (r *row) Dragged(e *fyne.DragEvent) {
	if r.drag != nil {
		r.drag(r.id, e)
	}
}

func (r *row) DragEnd() {
	r.lastTapped = time.Time{}
	if r.dragEnd != nil {
		r.dragEnd()
	}
}

// formatSize returns n bytes in the units Finder and Explorer use, in
// thousands.
func formatSize(n int64) string {
	if n < 1000 {
		if n == 1 {
			return lang.L("1 byte")
		}
		return lang.L("{{.Count}} bytes", map[string]any{"Count": n})
	}
	units := []string{"KB", "MB", "GB", "TB"}
	f := float64(n) / 1000
	i := 0
	for f >= 999.5 && i < len(units)-1 {
		f /= 1000
		i++
	}
	if f < 9.95 {
		return fmt.Sprintf("%.1f %s", f, units[i])
	}
	return fmt.Sprintf("%.0f %s", f, units[i])
}
