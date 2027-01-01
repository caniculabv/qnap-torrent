package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsPrivateIP(t *testing.T) {
	cases := []struct {
		name       string
		remoteAddr string
		xff        string
		want       bool
	}{
		{name: "direct_lan_192", remoteAddr: "192.168.1.42:54321", want: true},
		{name: "direct_lan_10", remoteAddr: "10.0.0.15:54321", want: true},
		{name: "direct_lan_172", remoteAddr: "172.16.8.4:54321", want: true},
		{name: "direct_loopback_v4", remoteAddr: "127.0.0.1:54321", want: true},
		{name: "direct_loopback_v6", remoteAddr: "[::1]:54321", want: true},
		{name: "proxy_v4_xff_192", remoteAddr: "127.0.0.1:54321", xff: "192.168.1.42", want: true},
		{name: "proxy_v4_xff_10", remoteAddr: "127.0.0.1:54321", xff: "10.1.2.3", want: true},
		{name: "proxy_v4_xff_172", remoteAddr: "127.0.0.1:54321", xff: "172.20.0.9", want: true},
		{name: "proxy_v6_xff_192", remoteAddr: "[::1]:54321", xff: "192.168.1.42", want: true},
		{name: "proxy_v4_xff_chain_private", remoteAddr: "127.0.0.1:54321", xff: "192.168.1.42, 10.0.0.1", want: true},
		{name: "proxy_v4_xff_public", remoteAddr: "127.0.0.1:54321", xff: "203.0.113.10", want: false},
		{name: "proxy_v4_xff_chain_public", remoteAddr: "127.0.0.1:54321", xff: "203.0.113.10, 192.168.1.1", want: false},
		{name: "proxy_v4_xff_invalid", remoteAddr: "127.0.0.1:54321", xff: "not-an-ip", want: false},
		{name: "non_loopback_with_xff_rejected", remoteAddr: "192.168.1.50:54321", xff: "192.168.1.42", want: false},
		{name: "direct_public_rejected", remoteAddr: "203.0.113.10:54321", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
			req.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				req.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := isPrivateIP(req); got != tc.want {
				t.Fatalf("isPrivateIP(remote=%q, xff=%q) = %v, want %v", tc.remoteAddr, tc.xff, got, tc.want)
			}
		})
	}
}

func TestProxiedLANRequestsAndPrefixMiddleware(t *testing.T) {
	app := &App{cfg: Config{ApiToken: "secret-test-token"}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ping", app.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	handler := lanOnlyHTTP(withSimpleTorrentPrefix(mux))

	cases := []struct {
		name       string
		path       string
		remoteAddr string
		xff        string
		token      string
		wantCode   int
	}{
		{name: "prefix_redirect", path: "/SimpleTorrent", remoteAddr: "127.0.0.1:50000", wantCode: http.StatusFound},
		{name: "proxied_lan_prefix_api", path: "/SimpleTorrent/api/ping", remoteAddr: "127.0.0.1:50000", xff: "192.168.1.25", wantCode: http.StatusOK},
		{name: "proxied_lan_root_api", path: "/api/ping", remoteAddr: "127.0.0.1:50000", xff: "10.0.0.8", wantCode: http.StatusOK},
		{name: "proxied_v6_lan_api", path: "/SimpleTorrent/api/ping", remoteAddr: "[::1]:50000", xff: "172.16.0.12", wantCode: http.StatusOK},
		{name: "proxied_public_no_token", path: "/SimpleTorrent/api/ping", remoteAddr: "127.0.0.1:50000", xff: "203.0.113.10", wantCode: http.StatusUnauthorized},
		{name: "proxied_public_valid_token", path: "/SimpleTorrent/api/ping", remoteAddr: "127.0.0.1:50000", xff: "203.0.113.10", token: "secret-test-token", wantCode: http.StatusOK},
		{name: "direct_lan_no_token", path: "/api/ping", remoteAddr: "192.168.1.25:50000", wantCode: http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				req.Header.Set("X-Forwarded-For", tc.xff)
			}
			if tc.token != "" {
				req.Header.Set("X-API-Token", tc.token)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("GET %s (remote=%q, xff=%q) got %d, want %d", tc.path, tc.remoteAddr, tc.xff, rec.Code, tc.wantCode)
			}
		})
	}
}
