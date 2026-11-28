package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jedisct1/go-minisign"
	"github.com/ulikunitz/xz"
	"golang.org/x/crypto/blake2b"
)

// testKey signs like minisign 0.12 (prehashed), which go-minisign can't do.
type testKey struct {
	id   [8]byte
	priv ed25519.PrivateKey
	pub  minisign.PublicKey
}

func newTestKey(t *testing.T) *testKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	k := &testKey{priv: priv}
	rand.Read(k.id[:])
	k.pub, err = parseKey(k.encodedPublic())
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// encodedPublic is the contents of the key's .pub file.
func (k *testKey) encodedPublic() string {
	b := append([]byte("Ed"), k.id[:]...)
	b = append(b, k.priv.Public().(ed25519.PublicKey)...)
	return "untrusted comment: minisign public key\n" + base64.StdEncoding.EncodeToString(b) + "\n"
}

func (k *testKey) sign(data []byte) []byte {
	h := blake2b.Sum512(data)
	sig := ed25519.Sign(k.priv, h[:])
	trusted := "timestamp:1764288000\tfile:release.json\thashed"
	global := ed25519.Sign(k.priv, append(append([]byte{}, sig...), trusted...))
	b := append([]byte("ED"), k.id[:]...)
	b = append(b, sig...)
	return []byte("untrusted comment: signature from minisign secret key\n" +
		base64.StdEncoding.EncodeToString(b) + "\n" +
		"trusted comment: " + trusted + "\n" +
		base64.StdEncoding.EncodeToString(global) + "\n")
}

// release is a fake release server.
type release struct {
	srv   *httptest.Server
	files map[string][]byte
}

func newRelease(t *testing.T) *release {
	r := &release{files: map[string][]byte{}}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, ok := r.files[req.URL.Path]
		if !ok {
			http.NotFound(w, req)
			return
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func (r *release) manifestURL() string { return r.srv.URL + "/release.json" }

// publish serves a signed manifest for version, with pkg as this platform's
// package.
func (r *release) publish(t *testing.T, k *testKey, version, name string, pkg []byte) *Manifest {
	t.Helper()
	sum := sha256.Sum256(pkg)
	m := &Manifest{
		Version:   version,
		NotesURL:  "https://example.com/v" + version,
		Changelog: "## [" + version + "] - 2026-11-28\n\n- Notes.\n",
		Assets: map[string]Asset{
			Platform: {URL: r.srv.URL + "/" + name, Size: int64(len(pkg)), SHA256: hex.EncodeToString(sum[:])},
		},
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	r.files["/"+name] = pkg
	r.files["/release.json"] = data
	r.files["/release.json.minisig"] = k.sign(data)
	return m
}

type entry struct {
	name string
	body string
	typ  byte
	mode int64
}

func makeTar(t *testing.T, w io.Writer, entries []entry) {
	t.Helper()
	tw := tar.NewWriter(w)
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		mode := e.mode
		if mode == 0 {
			mode = 0o644
		}
		hdr := &tar.Header{Name: e.name, Typeflag: typ, Mode: mode, Size: int64(len(e.body))}
		if typ != tar.TypeReg {
			hdr.Size = 0
			hdr.Linkname = e.body
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if typ == tar.TypeReg {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
}

func tarGz(t *testing.T, entries ...entry) []byte {
	var b bytes.Buffer
	gw := gzip.NewWriter(&b)
	makeTar(t, gw, entries)
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func tarXz(t *testing.T, entries ...entry) []byte {
	var b bytes.Buffer
	xw, err := xz.NewWriter(&b)
	if err != nil {
		t.Fatal(err)
	}
	makeTar(t, xw, entries)
	if err := xw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func zipOf(t *testing.T, entries ...entry) []byte {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
