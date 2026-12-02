package browser

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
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
// soon after opens it, as in Fyne's file dialog.
type row struct {
	widget.BaseWidget
	icon                 *widget.Icon
	name, size, modified *widget.Label
	// id is the item shown. choose selects it, and open opens it.
	id         widget.ListItemID
	choose     func(widget.ListItemID)
	open       func(widget.ListItemID)
	lastTapped time.Time
}

func newRow(choose, open func(widget.ListItemID)) *row {
	r := &row{
		icon:     widget.NewIcon(nil),
		name:     widget.NewLabel(""),
		size:     widget.NewLabelWithStyle("", fyne.TextAlignTrailing, fyne.TextStyle{}),
		modified: widget.NewLabel(""),
		choose:   choose,
		open:     open,
	}
	r.name.Truncation = fyne.TextTruncateEllipsis
	r.modified.Truncation = fyne.TextTruncateClip
	r.ExtendBaseWidget(r)
	return r
}

func (r *row) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.New(columns{}, r.icon, r.name, r.size, r.modified))
}

// set shows e, the item id.
func (r *row) set(id widget.ListItemID, e files.Entry) {
	if r.id != id {
		r.lastTapped = time.Time{}
	}
	r.id = id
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

func (r *row) Tapped(*fyne.PointEvent) {
	r.choose(r.id)
	now := time.Now()
	if now.Sub(r.lastTapped) < fyne.CurrentApp().Driver().DoubleTapDelay() {
		r.open(r.id)
		now = time.Time{}
	}
	r.lastTapped = now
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
