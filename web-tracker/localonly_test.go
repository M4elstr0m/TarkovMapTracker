package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNormalizeLocalListen(t *testing.T) {
	valid := map[string]string{
		"127.0.0.1:17321":      "127.0.0.1:17321",
		"localhost:17321":      "127.0.0.1:17321",
		"[::1]:17321":          "[::1]:17321",
		"192.168.1.50:17321":   "192.168.1.50:17321",
		"10.0.0.5:17321":       "10.0.0.5:17321",
		"172.16.0.1:17321":     "172.16.0.1:17321",
		"[fd00::1]:17321":      "[fd00::1]:17321",
		"[fe80::1%eth0]:17321": "[fe80::1%eth0]:17321",
		"0.0.0.0:17321":        "0.0.0.0:17321",
		"[::]:17321":           "[::]:17321",
	}
	for in, want := range valid {
		got, err := normalizeLocalListen(in)
		if err != nil || got != want {
			t.Errorf("normalizeLocalListen(%q) = %q, %v; want %q, nil", in, got, err, want)
		}
	}
	invalid := []string{
		"", "127.0.0.1", ":17321",
		"8.8.8.8:17321", "172.32.0.1:17321", "192.169.1.1:17321",
		"100.64.0.1:17321", "example.com:17321", "[2001:db8::1]:17321",
	}
	for _, in := range invalid {
		if got, err := normalizeLocalListen(in); err == nil {
			t.Errorf("normalizeLocalListen(%q) = %q, nil; want error", in, got)
		}
	}
}

func TestPushURLLocalOnly(t *testing.T) {
	valid := []string{
		"http://127.0.0.1:17321",
		"http://localhost:17321",
		"http://[::1]:17321",
		"http://192.168.1.50:17321",
		"http://10.0.0.2:17321",
		"http://172.16.1.1:17321",
		"http://[fd00::1]:17321",
	}
	for _, in := range valid {
		got, err := normalizePushURL(in)
		if err != nil {
			t.Errorf("normalizePushURL(%q) unexpected error: %v", in, err)
			continue
		}
		if !strings.HasSuffix(got, "/api/ingest") {
			t.Errorf("normalizePushURL(%q) = %q; missing /api/ingest", in, got)
		}
	}
	invalid := []string{
		"", "http://8.8.8.8:17321", "http://example.com:17321",
		"http://0.0.0.0:17321", "http://[::]:17321",
		"http://100.64.0.1:17321", "http://user:pass@127.0.0.1:17321",
		"ftp://127.0.0.1:17321",
	}
	for _, in := range invalid {
		if got, err := normalizePushURL(in); err == nil {
			t.Errorf("normalizePushURL(%q) = %q, nil; want error", in, got)
		}
	}
}

func TestLocalOnlyMiddleware(t *testing.T) {
	allowed := true
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed {
			t.Error("unexpected handler call")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	h := localOnly(next)

	cases := []struct {
		name       string
		remote     string
		host       string
		origin     string
		wantStatus int
	}{
		{"loopback", "127.0.0.1:5000", "127.0.0.1:17321", "", http.StatusNoContent},
		{"private lan", "192.168.1.20:5000", "192.168.1.50:17321", "http://192.168.1.50:17321", http.StatusNoContent},
		{"ipv6 private", "[fd00::2]:5000", "[fd00::1]:17321", "http://[fd00::1]:17321", http.StatusNoContent},
		{"public remote", "8.8.8.8:5000", "192.168.1.50:17321", "", http.StatusForbidden},
		{"public host", "192.168.1.20:5000", "example.com:17321", "", http.StatusForbidden},
		{"public origin", "192.168.1.20:5000", "192.168.1.50:17321", "https://evil.example", http.StatusForbidden},
		{"wildcard host", "192.168.1.20:5000", "0.0.0.0:17321", "", http.StatusForbidden},
	}
	for _, tc := range cases {
		allowed = tc.wantStatus == http.StatusNoContent
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:17321/healthz", nil)
		req.RemoteAddr = tc.remote
		req.Host = tc.host
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.wantStatus {
			t.Errorf("%s: status = %d; want %d", tc.name, rec.Code, tc.wantStatus)
		}
	}
}

func TestPusherDoesNotFollowRedirects(t *testing.T) {
	var hit atomic.Int32
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer external.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, external.URL, http.StatusFound)
	}))
	defer redirector.Close()

	p, err := NewPusher(redirector.URL, "secret")
	if err != nil {
		t.Fatalf("NewPusher: %v", err)
	}
	if err := p.send(context.Background(), pushUpdate{Filename: "2026-09-04[18-33]_1, 2, 3_1, 2, 3, 4_5.0 (0).png"}); err == nil {
		t.Fatal("send succeeded through redirect; want error")
	}
	if hit.Load() != 0 {
		t.Fatalf("redirect target was contacted %d times; want 0", hit.Load())
	}
}
