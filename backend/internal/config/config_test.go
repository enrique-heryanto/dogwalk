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

func TestLoadCookieSecure(t *testing.T) {
	for k, v := range map[string]string{
		"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x", "JWT_SECRET": "s",
		"STRIPE_SECRET_KEY": "sk", "STRIPE_WEBHOOK_SECRET": "wh", "STRIPE_PRODUCT_ID": "p",
		"VAPID_PUBLIC_KEY":  "BIIx6TIKaz6XLjLkto7IrUviR6hoUAMgoNv2whD2GPggFfloEk762tlJjAXodSwVMJ5vAmPGJJQ_rfrw_tbAO5U",
		"VAPID_PRIVATE_KEY": "TvVz5VPIDRcw2MAGTYedJbdRJC7jCOM9uiohvkHW8DA",
		"VAPID_SUBJECT":     "mailto:dev@example.com",
	} {
		t.Setenv(k, v)
	}
	for env, want := range map[string]bool{"": true, "false": false, "true": true} {
		t.Setenv("COOKIE_SECURE", env)
		cfg, err := Load()
		if err != nil || cfg.CookieSecure != want {
			t.Errorf("COOKIE_SECURE=%q: CookieSecure = %v, err = %v; want %v", env, cfg.CookieSecure, err, want)
		}
	}
	t.Setenv("COOKIE_SECURE", "nope")
	if _, err := Load(); err == nil {
		t.Error("COOKIE_SECURE=nope: want error")
	}
}
