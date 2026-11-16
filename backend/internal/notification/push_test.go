package notification

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Sends through the real webpush-go path to a fake push service and checks
// the request it gets: VAPID identity, TTL, Topic, Urgency, and that the
// status code comes back unchanged.
func TestWebPushSenderRequest(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	vapid, _ := ecdh.P256().GenerateKey(rand.Reader)
	browser, _ := ecdh.P256().GenerateKey(rand.Reader)
	authSecret := make([]byte, 16)
	_, _ = rand.Read(authSecret)

	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.WriteHeader(http.StatusGone)
	}))
	defer srv.Close()

	sender := NewWebPushSender(VAPIDKeys{
		PublicKey:  enc(vapid.PublicKey().Bytes()),
		PrivateKey: enc(vapid.Bytes()),
		Subject:    "mailto:dev@example.com",
	})
	status, err := sender.Send(context.Background(), Subscription{
		Endpoint: srv.URL + "/push/abc",
		P256dh:   enc(browser.PublicKey().Bytes()),
		Auth:     enc(authSecret),
	}, Message{Title: "t", Body: "b", URL: "/chat/1", Tag: "chat-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusGone {
		t.Errorf("status = %d, want 410", status)
	}

	if h := got.Header.Get("TTL"); h != "1200" {
		t.Errorf("TTL = %q, want 1200", h)
	}
	if h := got.Header.Get("Topic"); h != "chat-1" {
		t.Errorf("Topic = %q, want chat-1", h)
	}
	if h := got.Header.Get("Urgency"); h != "high" {
		t.Errorf("Urgency = %q, want high", h)
	}

	// Authorization: vapid t=<jwt>, k=<our public key>
	auth := got.Header.Get("Authorization")
	if !strings.Contains(auth, "k="+enc(vapid.PublicKey().Bytes())) {
		t.Errorf("Authorization %q lacks our VAPID public key", auth)
	}
	jwt := strings.TrimSuffix(strings.SplitN(strings.TrimPrefix(auth, "vapid t="), ",", 2)[0], ",")
	claimsJSON, err := base64.RawURLEncoding.DecodeString(strings.Split(jwt, ".")[1])
	if err != nil {
		t.Fatalf("decode JWT claims from %q: %v", auth, err)
	}
	var claims struct{ Sub, Aud string }
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		t.Fatal(err)
	}
	if claims.Sub != "mailto:dev@example.com" {
		t.Errorf("JWT sub = %q, want mailto:dev@example.com", claims.Sub)
	}
	if claims.Aud != srv.URL {
		t.Errorf("JWT aud = %q, want %q", claims.Aud, srv.URL)
	}
}
