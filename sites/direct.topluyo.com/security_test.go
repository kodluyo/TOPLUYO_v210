package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-memdb"
)

func initTestMemDB(t *testing.T) {
	t.Helper()
	var err error
	mdb, err = memdb.NewMemDB(createSchema())
	if err != nil {
		t.Fatalf("failed to init memdb: %v", err)
	}
}

func TestDirectSignalAuthAndLoopback(t *testing.T) {
	initTestMemDB(t)

	origSecret := directSignalSecret
	t.Cleanup(func() { directSignalSecret = origSecret })

	directSignalSecret = "super-secret-signal-key"

	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		url        string
		secret     string
		wantCode   int
	}{
		{
			name:       "valid loopback and secret",
			remoteAddr: "127.0.0.1:45678",
			headers:    map[string]string{"X-Direct-Signal-Secret": "super-secret-signal-key"},
			url:        "/!direct-signal?part=1,2,3&message=ok",
			secret:     "super-secret-signal-key",
			wantCode:   http.StatusOK,
		},
		{
			name:       "valid ipv6 loopback and secret",
			remoteAddr: "[::1]:45678",
			headers:    map[string]string{"X-Direct-Signal-Secret": "super-secret-signal-key"},
			url:        "/!direct-signal?part=1,2,3&message=ok",
			secret:     "super-secret-signal-key",
			wantCode:   http.StatusOK,
		},
		{
			name:       "missing secret header",
			remoteAddr: "127.0.0.1:45678",
			url:        "/!direct-signal?part=1,2,3&message=ok",
			secret:     "super-secret-signal-key",
			wantCode:   http.StatusUnauthorized,
		},
		{
			name:       "wrong secret header",
			remoteAddr: "127.0.0.1:45678",
			headers:    map[string]string{"X-Direct-Signal-Secret": "wrong-secret"},
			url:        "/!direct-signal?part=1,2,3&message=ok",
			secret:     "super-secret-signal-key",
			wantCode:   http.StatusUnauthorized,
		},
		{
			name:       "unconfigured secret rejected",
			remoteAddr: "127.0.0.1:45678",
			headers:    map[string]string{"X-Direct-Signal-Secret": "anything"},
			url:        "/!direct-signal?part=1,2,3&message=ok",
			secret:     "",
			wantCode:   http.StatusForbidden,
		},
		{
			name:       "non-loopback remote addr rejected",
			remoteAddr: "203.0.113.10:55555",
			headers:    map[string]string{"X-Direct-Signal-Secret": "super-secret-signal-key"},
			url:        "/!direct-signal?part=1,2,3&message=ok",
			secret:     "super-secret-signal-key",
			wantCode:   http.StatusForbidden,
		},
		{
			name:       "forwarded header on loopback rejected",
			remoteAddr: "127.0.0.1:45678",
			headers: map[string]string{
				"X-Direct-Signal-Secret": "super-secret-signal-key",
				"X-Forwarded-For":        "203.0.113.10",
			},
			url:      "/!direct-signal?part=1,2,3&message=ok",
			secret:   "super-secret-signal-key",
			wantCode: http.StatusForbidden,
		},
		{
			name:       "cloudflare header on loopback rejected",
			remoteAddr: "127.0.0.1:45678",
			headers: map[string]string{
				"X-Direct-Signal-Secret": "super-secret-signal-key",
				"CF-Connecting-IP":       "203.0.113.10",
			},
			url:      "/!direct-signal?part=1,2,3&message=ok",
			secret:   "super-secret-signal-key",
			wantCode: http.StatusForbidden,
		},
		{
			name:       "invalid part parameter rejected",
			remoteAddr: "127.0.0.1:45678",
			headers:    map[string]string{"X-Direct-Signal-Secret": "super-secret-signal-key"},
			url:        "/!direct-signal?part=1,2&message=ok",
			secret:     "super-secret-signal-key",
			wantCode:   http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			directSignalSecret = tc.secret
			t.Setenv("DIRECT_SIGNAL_SECRET", "")
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			req.RemoteAddr = tc.remoteAddr
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rr := httptest.NewRecorder()
			directSignalHandler(rr, req)
			if rr.Code != tc.wantCode {
				t.Fatalf("got status %d, want %d (body: %q)", rr.Code, tc.wantCode, rr.Body.String())
			}
		})
	}
}

func TestDirectCheckOrigin(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "")

	defaultCases := []struct {
		origin string
		want   bool
	}{
		{"", true},
		{"https://topluyo.com", true},
		{"https://app.topluyo.com", true},
		{"http://sub.app.topluyo.com:3001", true},
		{"https://evil.com", false},
		{"https://eviltopluyo.com", false},
		{"https://topluyo.com.evil.com", false},
		{"null", false},
		{"javascript:alert(1)", false},
	}
	for _, tc := range defaultCases {
		req := httptest.NewRequest(http.MethodGet, "/!direct", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if got := checkOrigin(req); got != tc.want {
			t.Fatalf("default checkOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}

	t.Setenv("ALLOWED_ORIGINS", "https://chat.example.org, https://*.mydomain.net, localhost:3001")
	customCases := []struct {
		origin string
		want   bool
	}{
		{"", true},
		{"https://chat.example.org", true},
		{"https://chat.example.org:443", true},
		{"https://chat.example.org:8443", false},
		{"http://chat.example.org", false},
		{"https://app.mydomain.net", true},
		{"http://app.mydomain.net", false},
		{"https://mydomain.net", false},
		{"http://localhost:3001", true},
		{"http://localhost:9999", false},
		{"https://topluyo.com", false},
	}
	for _, tc := range customCases {
		req := httptest.NewRequest(http.MethodGet, "/!direct", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if got := checkOrigin(req); got != tc.want {
			t.Fatalf("custom checkOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
}
