package main

import (
	"testing"

	"fyne.io/fyne/v2/lang"
)

// The translation files load only if none of their keys is one go-i18n
// reserves, such as "Other" (a plural form).
func TestTranslationsLoad(t *testing.T) {
	if err := lang.AddTranslationsFS(translationsFS, "translations"); err != nil {
		t.Fatal(err)
	}
}
