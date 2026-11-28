package update

import (
	"errors"
	"fmt"

	"github.com/jedisct1/go-minisign"
)

// ErrVerification means a manifest's signature, or a download's size or
// SHA-256, didn't match. Whatever failed is discarded.
var ErrVerification = errors.New("update failed verification")

// ParseKey parses a minisign public key, either the contents of a .pub file
// or the bare base64 key.
func ParseKey(s string) (minisign.PublicKey, error) {
	if k, err := minisign.DecodePublicKey(s); err == nil {
		return k, nil
	}
	return minisign.NewPublicKey(s)
}

// verify checks data against a minisign signature made by one of keys.
func verify(data, sig []byte, keys []minisign.PublicKey) error {
	s, err := minisign.DecodeSignature(string(sig))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrVerification, err)
	}
	for _, k := range keys {
		if k.KeyId != s.KeyId {
			continue
		}
		if _, err := k.Verify(data, s); err != nil {
			return fmt.Errorf("%w: %v", ErrVerification, err)
		}
		return nil
	}
	return fmt.Errorf("%w: signed with an untrusted key", ErrVerification)
}
