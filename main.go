package main

import (
	"context"
	"embed"
	"io/fs"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/lang"
	"github.com/jedisct1/go-minisign"

	"github.com/psrpinto/roger-companion/internal/ui"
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

func main() {
	a := app.New()

	if err := lang.AddTranslationsFS(translationsFS, "translations"); err != nil {
		fyne.LogError("failed to load translations", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.Lifecycle().SetOnStopped(cancel)

	updates := newUpdates(ctx, a)
	w := ui.NewWindow(a, updates)
	updates.OnFound = w.ShowSettings
	updates.Start()

	w.ShowAndRun()
	updates.ApplyPending()
}

// newUpdates sets up updates. Only packaged release builds check for them.
func newUpdates(ctx context.Context, a fyne.App) *ui.Updates {
	meta := a.Metadata()
	if !meta.Release {
		return ui.NewUpdates(ctx, a, nil, nil)
	}

	install, err := update.CurrentInstall()
	if err != nil {
		fyne.LogError("unknown installation, updates can only be downloaded", err)
	} else if err := install.Cleanup(); err != nil {
		fyne.LogError("failed to clean up after the last update", err)
	}

	keys, err := updateKeys()
	if err != nil {
		fyne.LogError("failed to load update keys", err)
		return ui.NewUpdates(ctx, a, nil, nil)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		fyne.LogError("no cache directory for updates", err)
		return ui.NewUpdates(ctx, a, nil, nil)
	}
	manifestURL := os.Getenv("UPDATE_URL")
	if manifestURL == "" {
		manifestURL = update.DefaultURL(meta.Custom["Repo"])
	}

	updater := &update.Updater{
		Checker: &update.Checker{ManifestURL: manifestURL, Keys: keys, Current: meta.Version},
		Dir:     filepath.Join(cache, a.UniqueID(), "updates"),
		AppName: meta.Name,
	}
	return ui.NewUpdates(ctx, a, updater, install)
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
