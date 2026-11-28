package update

import (
	"archive/tar"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jedisct1/go-minisign"
)

const appName = "App"

func checker(r *release, current string, keys ...*testKey) *Checker {
	c := &Checker{ManifestURL: r.manifestURL(), Current: current, HTTP: r.srv.Client()}
	for _, k := range keys {
		c.Keys = append(c.Keys, k.pub)
	}
	return c
}

func TestParseKeyAcceptsFileAndBareKey(t *testing.T) {
	k := newTestKey(t)
	file := k.encodedPublic()
	if _, err := parseKey(file); err != nil {
		t.Errorf("file: %v", err)
	}
	if _, err := parseKey(file[len("untrusted comment: minisign public key\n") : len(file)-1]); err != nil {
		t.Errorf("bare key: %v", err)
	}
	if _, err := parseKey("nonsense"); err == nil {
		t.Error("nonsense parsed")
	}
}

func TestCheckFindsNewerRelease(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	r.publish(t, k, "1.2.0", "app.zip", []byte("pkg"))

	m, err := checker(r, "1.1.9", k).Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if m == nil || m.Version != "1.2.0" || m.NotesURL != "https://example.com/v1.2.0" {
		t.Fatalf("got %+v", m)
	}
}

func TestCheckComparesSemver(t *testing.T) {
	k := newTestKey(t)
	for _, tc := range []struct {
		latest, current string
		want            bool
	}{
		{"1.0.0", "1.0.0", false},
		{"1.0.0", "1.0.1", false},
		{"1.10.0", "1.9.0", true},
		{"1.0.0", "1.0.0-rc.1", true},
		{"1.0.0-rc.2", "1.0.0-rc.1", true},
		{"1.0.0-rc.1", "1.0.0", false},
	} {
		r := newRelease(t)
		r.publish(t, k, tc.latest, "app.zip", []byte("pkg"))
		m, err := checker(r, tc.current, k).Check(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if got := m != nil; got != tc.want {
			t.Errorf("latest %s, current %s: update = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestCheckIgnoresReleaseWithoutPackageForPlatform(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	m := r.publish(t, k, "2.0.0", "app.zip", []byte("pkg"))
	m.Assets = map[string]Asset{"plan9-386": m.Assets[Platform]}
	republish(t, r, k, m)

	got, err := checker(r, "1.0.0", k).Check(context.Background())
	if err != nil || got != nil {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func republish(t *testing.T, r *release, k *testKey, m *Manifest) {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	r.files["/release.json"] = data
	r.files["/release.json.minisig"] = k.sign(data)
}

func TestCheckRejectsBadSignatures(t *testing.T) {
	trusted := newTestKey(t)
	other := newTestKey(t)

	t.Run("tampered", func(t *testing.T) {
		r := newRelease(t)
		r.publish(t, trusted, "2.0.0", "app.zip", []byte("pkg"))
		r.files["/release.json"] = append(r.files["/release.json"], ' ')
		_, err := checker(r, "1.0.0", trusted).Check(context.Background())
		if !errors.Is(err, ErrVerification) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("untrusted key", func(t *testing.T) {
		r := newRelease(t)
		r.publish(t, other, "2.0.0", "app.zip", []byte("pkg"))
		_, err := checker(r, "1.0.0", trusted).Check(context.Background())
		if !errors.Is(err, ErrVerification) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("same key ID, different key", func(t *testing.T) {
		forged := newTestKey(t)
		forged.id = trusted.id
		r := newRelease(t)
		r.publish(t, forged, "2.0.0", "app.zip", []byte("pkg"))
		_, err := checker(r, "1.0.0", trusted).Check(context.Background())
		if !errors.Is(err, ErrVerification) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("garbage signature", func(t *testing.T) {
		r := newRelease(t)
		r.publish(t, trusted, "2.0.0", "app.zip", []byte("pkg"))
		r.files["/release.json.minisig"] = []byte("not a signature")
		_, err := checker(r, "1.0.0", trusted).Check(context.Background())
		if !errors.Is(err, ErrVerification) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestCheckAcceptsEitherKeyDuringRotation(t *testing.T) {
	current, next := newTestKey(t), newTestKey(t)
	for _, signer := range []*testKey{current, next} {
		r := newRelease(t)
		r.publish(t, signer, "2.0.0", "app.zip", []byte("pkg"))
		m, err := checker(r, "1.0.0", current, next).Check(context.Background())
		if err != nil || m == nil {
			t.Fatalf("got %+v, %v", m, err)
		}
	}
}

func TestCheckReportsNoInfoOn404(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	_, err := checker(r, "1.0.0", k).Check(context.Background())
	if !errors.Is(err, ErrNoInfo) {
		t.Fatalf("got %v", err)
	}
}

func TestCheckReportsServerErrors(t *testing.T) {
	c := &Checker{ManifestURL: "http://127.0.0.1:1/release.json", Current: "1.0.0", Keys: []minisign.PublicKey{newTestKey(t).pub}}
	_, err := c.Check(context.Background())
	if err == nil || errors.Is(err, ErrNoInfo) || errors.Is(err, ErrVerification) {
		t.Fatalf("got %v", err)
	}
}

func TestStageExtractsEachPackageFormat(t *testing.T) {
	for _, tc := range []struct {
		name    string
		pkg     func(t *testing.T) []byte
		payload string
		check   string // file inside the payload, if it's a directory
	}{
		{"app.zip", func(t *testing.T) []byte {
			return zipOf(t, entry{name: "App.exe", body: "exe"})
		}, "App.exe", ""},
		{"app.tar.xz", func(t *testing.T) []byte {
			return tarXz(t,
				entry{name: "Makefile", body: "make"},
				entry{name: "usr/local/share/applications/app.desktop", body: "desktop"},
				entry{name: "usr/local/bin/App", body: "exe", mode: 0o755})
		}, "App", ""},
		{"app.app.tar.gz", func(t *testing.T) []byte {
			return tarGz(t,
				entry{name: "App.app/", typ: tar.TypeDir, mode: 0o755},
				entry{name: "App.app/Contents/", typ: tar.TypeDir, mode: 0o755},
				entry{name: "App.app/Contents/Info.plist", body: "plist"},
				entry{name: "App.app/Contents/MacOS/App", body: "exe", mode: 0o755})
		}, "App.app", "Contents/MacOS/App"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			k := newTestKey(t)
			r := newRelease(t)
			m := r.publish(t, k, "2.0.0", tc.name, tc.pkg(t))
			dir := t.TempDir()

			s, err := Stage(context.Background(), r.srv.Client(), m, dir, appName)
			if err != nil {
				t.Fatal(err)
			}
			if want := filepath.Join(dir, "2.0.0", tc.payload); s.Path != want {
				t.Fatalf("path %s, want %s", s.Path, want)
			}
			exe := filepath.Join(s.Path, tc.check)
			b, err := os.ReadFile(exe)
			if err != nil || string(b) != "exe" {
				t.Fatalf("read %s: %q, %v", exe, b, err)
			}
			if fi, _ := os.Stat(exe); fi.Mode().Perm()&0o100 == 0 {
				t.Errorf("%s isn't executable: %v", exe, fi.Mode())
			}
			entries, _ := os.ReadDir(filepath.Join(dir, "2.0.0"))
			if len(entries) != 2 {
				t.Errorf("staging dir holds %d entries, want only the payload and the manifest", len(entries))
			}
		})
	}
}

func TestStageRejectsMismatchedPackage(t *testing.T) {
	for name, tamper := range map[string]func(m *Manifest){
		"size": func(m *Manifest) {
			a := m.Assets[Platform]
			a.Size--
			m.Assets[Platform] = a
		},
		"sha256": func(m *Manifest) {
			a := m.Assets[Platform]
			a.SHA256 = "00" + a.SHA256[2:]
			m.Assets[Platform] = a
		},
	} {
		t.Run(name, func(t *testing.T) {
			k := newTestKey(t)
			r := newRelease(t)
			m := r.publish(t, k, "2.0.0", "app.zip", zipOf(t, entry{name: "App.exe", body: "exe"}))
			tamper(m)
			dir := t.TempDir()

			_, err := Stage(context.Background(), r.srv.Client(), m, dir, appName)
			if !errors.Is(err, ErrVerification) {
				t.Fatalf("got %v", err)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("%d entries left in the staging dir", len(entries))
			}
		})
	}
}

func TestStageRejectsUnsafeArchives(t *testing.T) {
	for name, pkg := range map[string][]byte{
		"traversal": tarGz(t, entry{name: "App.app/../../evil", body: "x"}),
		"absolute":  tarGz(t, entry{name: "/App.app/evil", body: "x"}),
		"symlink":   tarGz(t, entry{name: "App.app/link", typ: tar.TypeSymlink, body: "/etc"}),
		"no app":    tarGz(t, entry{name: "Other.app/x", body: "x"}),
	} {
		t.Run(name, func(t *testing.T) {
			k := newTestKey(t)
			r := newRelease(t)
			m := r.publish(t, k, "2.0.0", "app.app.tar.gz", pkg)
			dir := t.TempDir()
			if _, err := Stage(context.Background(), r.srv.Client(), m, dir, appName); err == nil {
				t.Fatal("staged")
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("%d entries left in the staging dir", len(entries))
			}
		})
	}
}

func TestStageReusesAndReplacesStagedVersions(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	dir := t.TempDir()
	pkg := zipOf(t, entry{name: "App.exe", body: "exe"})

	m := r.publish(t, k, "2.0.0", "app.zip", pkg)
	if _, err := Stage(context.Background(), r.srv.Client(), m, dir, appName); err != nil {
		t.Fatal(err)
	}
	delete(r.files, "/app.zip") // a second download would fail
	if _, err := Stage(context.Background(), r.srv.Client(), m, dir, appName); err != nil {
		t.Fatalf("not reused: %v", err)
	}

	m = r.publish(t, k, "2.1.0", "app.zip", pkg)
	if _, err := Stage(context.Background(), r.srv.Client(), m, dir, appName); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "2.1.0" {
		t.Errorf("staging dir holds %v, want only 2.1.0", entries)
	}
}

func TestPendingFindsEarlierUpdate(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	dir := filepath.Join(t.TempDir(), "updates")
	r.publish(t, k, "2.0.0", "app.zip", zipOf(t, entry{name: "App.exe", body: "exe"}))

	u := &Updater{Checker: checker(r, "1.0.0", k), Dir: dir, AppName: appName}
	if s := u.Pending(); s != nil {
		t.Fatalf("pending before any check: %+v", s)
	}
	staged := u.CheckAndStage(context.Background()).Staged
	if staged == nil {
		t.Fatal("nothing staged")
	}
	if staged.Changelog == "" {
		t.Error("staged update has no changelog")
	}

	// After a relaunch, without checking again. The update, changelog
	// included, comes from the saved manifest.
	r.srv.Close()
	u = &Updater{Checker: checker(r, "1.0.0", k), Dir: dir, AppName: appName}
	if s := u.Pending(); s == nil || *s != *staged {
		t.Errorf("got %+v, want %+v", s, staged)
	}

	// Once that version runs, or it's no longer staged, there's none.
	u.Checker.Current = "2.0.0"
	if s := u.Pending(); s != nil {
		t.Errorf("pending while running it: %+v", s)
	}
	u.Checker.Current = "1.0.0"
	os.RemoveAll(staged.Path)
	if s := u.Pending(); s != nil {
		t.Errorf("pending without its package: %+v", s)
	}
}

func TestCheckAndStageRemovesStaleUpdates(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	dir := filepath.Join(t.TempDir(), "updates")
	r.publish(t, k, "2.0.0", "app.zip", zipOf(t, entry{name: "App.exe", body: "exe"}))

	u := &Updater{Checker: checker(r, "1.0.0", k), Dir: dir, AppName: appName}
	res := u.CheckAndStage(context.Background())
	if res.Err != nil || res.Staged == nil || res.Staged.Version != "2.0.0" {
		t.Fatalf("got %+v", res)
	}

	// Once 2.0.0 is running, its staged copy goes away.
	u.Checker.Current = "2.0.0"
	if res := u.CheckAndStage(context.Background()); res.Err != nil || res.Staged != nil {
		t.Fatalf("got %+v", res)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("%s still exists", dir)
	}
}

func TestCheckNowRecordsAnsweredChecks(t *testing.T) {
	k := newTestKey(t)
	r := newRelease(t)
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	var last time.Time
	s := Schedule{Now: func() time.Time { return now }, SetLastCheck: func(t time.Time) { last = t }}
	u := &Updater{Checker: checker(r, "1.0.0", k), Dir: filepath.Join(t.TempDir(), "updates"), AppName: appName}

	// No manifest yet: an answer, so it counts.
	if res := u.CheckNow(context.Background(), s); !errors.Is(res.Err, ErrNoInfo) || !last.Equal(now) {
		t.Errorf("404: got %+v, last check %v", res, last)
	}

	// A server error doesn't count, so the next poll retries.
	last = time.Time{}
	r.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	if res := u.CheckNow(context.Background(), s); res.Err == nil || !last.IsZero() {
		t.Errorf("502: got %+v, last check %v", res, last)
	}
}

func TestDue(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		last time.Time
		want bool
	}{
		{time.Time{}, true},
		{now.Add(-Interval), true},
		{now.Add(-Interval + time.Minute), false},
		{now.Add(-time.Hour), false},
		{now.Add(time.Hour), true},
	} {
		if got := due(now, tc.last); got != tc.want {
			t.Errorf("due(now, %v) = %v, want %v", tc.last, got, tc.want)
		}
	}
}

func TestCompleted(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{nil, true},
		{ErrNoInfo, true},
		{ErrVerification, true},
		{&statusError{"u", 403}, true},
		{&statusError{"u", 503}, false},
		{errors.New("connection refused"), false},
	} {
		if got := completed(tc.err); got != tc.want {
			t.Errorf("completed(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

// The fixture is signed by the minisign CLI, as releases are.
func TestVerifyAcceptsMinisignCLISignature(t *testing.T) {
	pub, _ := os.ReadFile("testdata/minisign.pub")
	data, _ := os.ReadFile("testdata/release.json")
	sig, _ := os.ReadFile("testdata/release.json.minisig")
	k, err := parseKey(string(pub))
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(data, sig, []minisign.PublicKey{k}); err != nil {
		t.Fatal(err)
	}
	if _, err := parseManifest(data); err != nil {
		t.Fatal(err)
	}
}
