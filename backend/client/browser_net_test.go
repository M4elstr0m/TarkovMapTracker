package client

import (
	"net/http"
	"net/http/httptest"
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
		"", "127.0.0.1", ":17321", "8.8.8.8:17321",
		"172.32.0.1:17321", "192.169.1.1:17321", "100.64.0.1:17321",
		"example.com:17321", "[2001:db8::1]:17321",
	}
	for _, in := range invalid {
		if got, err := normalizeLocalListen(in); err == nil {
			t.Errorf("normalizeLocalListen(%q) = %q, nil; want error", in, got)
		}
	}
}

func TestLocalOnlyMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
