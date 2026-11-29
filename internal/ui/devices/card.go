package devices

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// card shows content on a bordered surface. Fyne's widget.Card stands out
// only by its shadow, which doesn't show on the black dark background.
type card struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

func newCard(content fyne.CanvasObject) *card {
	c := &card{content: content}
	c.ExtendBaseWidget(c)
	return c
}

func (c *card) CreateRenderer() fyne.WidgetRenderer {
	background := canvas.NewRectangle(nil)
	r := &cardRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(background, container.NewPadded(c.content))),
		card:           c,
		background:     background,
	}
	r.applyTheme()
	return r
}

// cardRenderer lays the card out as a simple renderer does, and applies the
// theme's colours to its background on each refresh.
type cardRenderer struct {
	fyne.WidgetRenderer
	card       *card
	background *canvas.Rectangle
}

func (r *cardRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

func (r *cardRenderer) applyTheme() {
	th := r.card.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.background.FillColor = th.Color(theme.ColorNameInputBackground, v)
	r.background.StrokeColor = th.Color(theme.ColorNameSeparator, v)
	r.background.StrokeWidth = 1
	r.background.CornerRadius = th.Size(theme.SizeNameInputRadius)
	r.background.Refresh()
}
