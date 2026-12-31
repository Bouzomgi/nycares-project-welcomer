package httpservice

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSendMessage_AttemptedOnce(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"server error": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
		"timeout":      func(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) },
	}
	for name, handler := range handlers {
		t.Run(name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				handler(w, r)
			}))
			defer srv.Close()

			svc, err := NewHttpService(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			svc.client.Timeout = 50 * time.Millisecond

			if _, err := svc.SendMessage(context.Background(), "channel", "hello"); err == nil {
				t.Fatal("expected error, got nil")
			}
			if got := hits.Load(); got != 1 {
				t.Errorf("attempts = %d, want 1", got)
			}
		})
	}
}
