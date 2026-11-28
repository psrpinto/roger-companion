package main

import (
	"embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

//go:embed translations/*.json
var translationsFS embed.FS

func main() {
	a := app.NewWithID("io.github.psrpinto.roger-companion")
	w := a.NewWindow("Roger")

	if err := lang.AddTranslationsFS(translationsFS, "translations"); err != nil {
		fyne.LogError("failed to load translations", err)
	}

	w.SetContent(widget.NewLabel(lang.L("Hello World!")))
	w.ShowAndRun()
}
