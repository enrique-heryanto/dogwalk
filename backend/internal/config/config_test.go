package config

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestVAPIDValidate(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	newKey := func() *ecdh.PrivateKey {
		k, err := ecdh.P256().GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	k, other := newKey(), newKey()
	pub, priv := enc(k.PublicKey().Bytes()), enc(k.Bytes())

	tests := []struct {
		name    string
		cfg     VAPIDConfig
		wantErr bool
	}{
		{"valid mailto", VAPIDConfig{pub, priv, "mailto:dev@example.com"}, false},
		{"valid https", VAPIDConfig{pub, priv, "https://example.com"}, false},
		{"bad subject", VAPIDConfig{pub, priv, "dev@example.com"}, true},
		{"mismatched pair", VAPIDConfig{enc(other.PublicKey().Bytes()), priv, "mailto:dev@example.com"}, true},
		{"padded base64", VAPIDConfig{pub + "=", priv, "mailto:dev@example.com"}, true},
		{"short private key", VAPIDConfig{pub, enc([]byte("short")), "mailto:dev@example.com"}, true},
	}
	for _, tt := range tests {
		if err := tt.cfg.validate(); (err != nil) != tt.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", tt.name, err, tt.wantErr)
		}
	}
}
