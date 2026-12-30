package discord

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostMessage(t *testing.T) {
	var path, auth, body string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		path, auth, body = r.URL.Path, r.Header.Get("Authorization"), string(b)
		w.WriteHeader(status)
	}))
	defer srv.Close()

	c := NewClient(Config{BotToken: "tok", ChannelID: "42", ApiBaseURL: srv.URL + "/"})
	if err := c.PostMessage(context.Background(), Message{Content: "@everyone"}); err != nil {
		t.Fatal(err)
	}
	if path != "/channels/42/messages" || auth != "Bot tok" {
		t.Errorf("path = %q, auth = %q", path, auth)
	}
	if !strings.Contains(body, `"allowed_mentions":{"parse":[]}`) {
		t.Errorf("mentions not disabled: %s", body)
	}

	status = http.StatusForbidden
	if err := c.PostMessage(context.Background(), Message{Content: "x"}); err == nil {
		t.Fatal("expected error on 403")
	}
}

func TestVerifySignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(pub)
	sig := hex.EncodeToString(ed25519.Sign(priv, []byte("123body")))

	if !VerifySignature(key, sig, "123", "body") {
		t.Error("valid signature rejected")
	}
	for name, ok := range map[string]bool{
		"tampered body":   VerifySignature(key, sig, "123", "other"),
		"other timestamp": VerifySignature(key, sig, "124", "body"),
		"no signature":    VerifySignature(key, "", "123", "body"),
		"bad key":         VerifySignature("zz", sig, "123", "body"),
	} {
		if ok {
			t.Errorf("%s accepted", name)
		}
	}
}
