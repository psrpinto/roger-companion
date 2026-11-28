package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
	"github.com/jedisct1/go-minisign"

	"github.com/psrpinto/roger-companion/internal/update"
)

//go:embed translations/*.json
var translationsFS embed.FS

// The keys that sign update manifests: minisign.pub, plus minisign.next.pub
// while a key rotation is under way.
//
//go:embed minisign*.pub
var keysFS embed.FS

// testPublicKey is an extra trusted update key, set only with -ldflags in
// builds made to test updates locally.
var testPublicKey string

const lastCheckKey = "update.lastCheck"

func main() {
	a := app.New()
	w := a.NewWindow(a.Metadata().Name)

	if err := lang.AddTranslationsFS(translationsFS, "translations"); err != nil {
		fyne.LogError("failed to load translations", err)
	}

	// Only packaged release builds check for updates.
	if a.Metadata().Release {
		startUpdater(a)
	}

	w.SetContent(widget.NewLabel(lang.L("Hello World!")))
	w.ShowAndRun()
}

// startUpdater runs automatic update checks until the app stops.
func startUpdater(a fyne.App) {
	keys, err := updateKeys()
	if err != nil {
		fyne.LogError("failed to load update keys", err)
		return
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		fyne.LogError("no cache directory for updates", err)
		return
	}
	meta := a.Metadata()
	manifestURL := os.Getenv("UPDATE_URL")
	if manifestURL == "" {
		manifestURL = update.DefaultURL(meta.Custom["Repo"])
	}

	u := &update.Updater{
		Checker: &update.Checker{ManifestURL: manifestURL, Keys: keys, Current: meta.Version},
		Dir:     filepath.Join(cache, a.UniqueID(), "updates"),
		AppName: meta.Name,
	}
	prefs := a.Preferences()
	ctx, cancel := context.WithCancel(context.Background())
	a.Lifecycle().SetOnStopped(cancel)

	go u.Run(ctx, update.Schedule{
		Now: time.Now,
		LastCheck: func() time.Time {
			t, _ := time.Parse(time.RFC3339, prefs.String(lastCheckKey))
			return t
		},
		SetLastCheck: func(t time.Time) {
			prefs.SetString(lastCheckKey, t.UTC().Format(time.RFC3339))
		},
		// Logged only until the update screen exists.
		OnResult: func(r update.Result) {
			switch {
			case r.Staged != nil:
				log.Printf("update %s staged at %s", r.Staged.Version, r.Staged.Path)
			case errors.Is(r.Err, update.ErrVerification):
				fyne.LogError("an update failed verification and was discarded", r.Err)
			}
		},
	})
}

// updateKeys returns the embedded update keys, plus the test key if set.
func updateKeys() ([]minisign.PublicKey, error) {
	files, err := fs.Glob(keysFS, "minisign*.pub")
	if err != nil {
		return nil, err
	}
	var encoded []string
	for _, f := range files {
		b, err := keysFS.ReadFile(f)
		if err != nil {
			return nil, err
		}
		encoded = append(encoded, string(b))
	}
	if testPublicKey != "" {
		encoded = append(encoded, testPublicKey)
	}
	var keys []minisign.PublicKey
	for _, e := range encoded {
		k, err := update.ParseKey(e)
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}
