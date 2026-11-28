package update

import (
	"embed"
	"io/fs"

	"github.com/jedisct1/go-minisign"
)

// The keys that sign manifests: minisign.pub, plus minisign.next.pub while
// a key rotation is under way.
//
//go:embed minisign*.pub
var keysFS embed.FS

// testPublicKey is an extra trusted key, set only with -ldflags in builds
// made to test updates locally.
var testPublicKey string

// TrustedKeys returns the keys that sign manifests, plus the test key if set.
func TrustedKeys() ([]minisign.PublicKey, error) {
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
		k, err := parseKey(e)
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}
