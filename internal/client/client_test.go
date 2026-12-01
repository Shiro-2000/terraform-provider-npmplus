package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// fakeNPMplus mimics the cookie behaviour of NPMplus: POST /api/tokens sets the
// __Host-Http-token cookie and every other endpoint rejects calls without it.
func fakeNPMplus(logins *int32, validToken *atomic.Value) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tokens", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["identity"] != "admin@example.com" || body["secret"] != "pw" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"Invalid password"}}`))
			return
		}
		n := atomic.AddInt32(logins, 1)
		tok := "tok" + string(rune('0'+n))
		validToken.Store(tok)
		http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: tok, Path: "/", Secure: true, HttpOnly: true})
		_, _ = w.Write([]byte(`{"expires":"2099-01-01T00:00:00.000Z"}`))
	})
	mux.HandleFunc("/api/nginx/streams/7", func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie(SessionCookie)
		if err != nil || ck.Value != validToken.Load() {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"Invalid or expired token"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":7,"incoming_port":"8888","forwarding_port":80,"forwarding_host":"h"}`))
	})
	return httptest.NewTLSServer(mux)
}

func TestCookieAuthAndReLogin(t *testing.T) {
	var logins int32
	var tok atomic.Value
	srv := fakeNPMplus(&logins, &tok)
	defer srv.Close()

	c, err := New(Config{URL: srv.URL, Username: "admin@example.com", Password: "pw", InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}

	var s Stream
	if err := c.Get(KindStream, 7, &s); err != nil {
		t.Fatal(err)
	}
	if s.ID != 7 || s.IncomingPort != 8888 {
		t.Fatalf("unexpected stream %+v", s)
	}
	if logins != 1 {
		t.Fatalf("expected one login, got %d", logins)
	}

	// Server invalidates the session; the client must log in again transparently.
	tok.Store("revoked")
	if err := c.Get(KindStream, 7, &s); err != nil {
		t.Fatal(err)
	}
	if logins != 2 {
		t.Fatalf("expected re-login, logins=%d", logins)
	}
}

func TestBadCredentials(t *testing.T) {
	var logins int32
	var tok atomic.Value
	srv := fakeNPMplus(&logins, &tok)
	defer srv.Close()

	c, _ := New(Config{URL: srv.URL, Username: "admin@example.com", Password: "nope", InsecureSkipVerify: true})
	if err := c.Login(); err == nil {
		t.Fatal("expected login failure")
	}
}

func TestNotFound(t *testing.T) {
	var logins int32
	var tok atomic.Value
	srv := fakeNPMplus(&logins, &tok)
	defer srv.Close()

	c, _ := New(Config{URL: srv.URL, Username: "admin@example.com", Password: "pw", InsecureSkipVerify: true})
	var s Stream
	if err := c.Get(KindStream, 99, &s); !IsNotFound(err) {
		t.Fatalf("expected not found, got %v", err)
	}
}
