package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCableCheckOrigin(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "")

	defaultCases := []struct {
		origin string
		want   bool
	}{
		{"", true},
		{"https://topluyo.com", true},
		{"https://app.topluyo.com", true},
		{"http://dev.topluyo.com:3051", true},
		{"https://evil.com", false},
		{"https://eviltopluyo.com", false},
		{"https://topluyo.com.evil.com", false},
		{"null", false},
	}
	for _, tc := range defaultCases {
		req := httptest.NewRequest(http.MethodGet, "/!cable/!public/room", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if got := checkOrigin(req); got != tc.want {
			t.Fatalf("default checkOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}

	t.Setenv("ALLOWED_ORIGINS", "https://chat.example.org, *.mydomain.net, localhost:3001")
	customCases := []struct {
		origin string
		want   bool
	}{
		{"", true},
		{"https://chat.example.org", true},
		{"http://chat.example.org", false},
		{"https://voice.mydomain.net", true},
		{"http://localhost:3001", true},
		{"http://localhost:3002", false},
		{"https://topluyo.com", false},
	}
	for _, tc := range customCases {
		req := httptest.NewRequest(http.MethodGet, "/!cable/!private/room", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if got := checkOrigin(req); got != tc.want {
			t.Fatalf("custom checkOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
}
