package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func resetJellyfinRefreshState() {
	jellyfinRefreshMu.Lock()
	jellyfinLastRefresh = time.Time{}
	jellyfinRefreshMu.Unlock()
}

func TestJellyfinSettingsNeverExposeAPIKey(t *testing.T) {
	dir := t.TempDir()
	app := &App{
		configPath: filepath.Join(dir, "config.json"),
		cfg: Config{
			ApiToken: "test-token",
			DataDir:  dir,
		},
	}

	rawKey := "super-secret-jellyfin-key-12345"
	postBody, _ := json.Marshal(map[string]any{
		"enabled": true,
		"url":     "  http://jellyfin.local:8096///  ",
		"api_key": "  " + rawKey + "\n",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/settings/jellyfin", bytes.NewReader(postBody))
	rec := httptest.NewRecorder()
	app.handleSettingsJellyfin(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), rawKey) {
		t.Fatalf("POST response leaked raw API key")
	}

	var got jellyfinSettingsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode POST response: %v", err)
	}
	if !got.Enabled || got.URL != "http://jellyfin.local:8096" || !got.HasAPIKey || !got.Configured {
		t.Fatalf("unexpected POST response: %+v", got)
	}

	info, err := os.Stat(app.configPath)
	if err != nil {
		t.Fatalf("config.json not written: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Fatalf("config.json perm = %o, want 0600", perm)
	}

	if app.cfg.JellyfinAPIKey != rawKey {
		t.Fatalf("expected stored API key to be trimmed, got %q", app.cfg.JellyfinAPIKey)
	}

	keepKeyBody, _ := json.Marshal(map[string]any{
		"enabled": true,
		"url":     "http://jellyfin.local:8096/",
		"api_key": "",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/settings/jellyfin", bytes.NewReader(keepKeyBody))
	rec = httptest.NewRecorder()
	app.handleSettingsJellyfin(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST keep key status = %d", rec.Code)
	}
	if app.cfg.JellyfinAPIKey != rawKey {
		t.Fatalf("expected blank api_key with non-empty url to keep existing key")
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/settings/jellyfin", nil)
	getRec := httptest.NewRecorder()
	app.handleSettingsJellyfin(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", getRec.Code)
	}
	if strings.Contains(getRec.Body.String(), rawKey) {
		t.Fatalf("GET response leaked raw API key")
	}

	clearBody, _ := json.Marshal(map[string]any{
		"enabled": true,
		"url":     "",
		"api_key": "ignored",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/settings/jellyfin", bytes.NewReader(clearBody))
	rec = httptest.NewRecorder()
	app.handleSettingsJellyfin(rec, req)
	if app.cfg.JellyfinEnabled || app.cfg.JellyfinAPIKey != "" || app.cfg.JellyfinURL != "" {
		t.Fatalf("expected empty url to clear key and disable Jellyfin, got %+v", app.cfg)
	}
}

func TestJellyfinTestEndpoint(t *testing.T) {
	expectedKey := "jf-test-key-xyz"
	expectedAuth := `MediaBrowser Token="` + expectedKey + `"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/System/Info" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Emby-Token") != expectedKey || r.Header.Get("Authorization") != expectedAuth {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ServerName":"QNAP-Jellyfin","Version":"10.9.11"}`))
	}))
	defer srv.Close()

	app := &App{
		cfg: Config{
			JellyfinEnabled: true,
			JellyfinURL:     "  " + srv.URL + "/  ",
			JellyfinAPIKey:  "  " + expectedKey + "  ",
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/settings/jellyfin/test", nil)
	rec := httptest.NewRecorder()
	app.handleSettingsJellyfinTest(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("test endpoint status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), expectedKey) {
		t.Fatalf("test response leaked raw API key")
	}

	var resp struct {
		OK         bool   `json:"ok"`
		ServerName string `json:"server_name"`
		Version    string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.OK || resp.ServerName != "QNAP-Jellyfin" || resp.Version != "10.9.11" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	badBody, _ := json.Marshal(map[string]string{"url": srv.URL, "api_key": "wrong-key"})
	req = httptest.NewRequest(http.MethodPost, "/api/settings/jellyfin/test", bytes.NewReader(badBody))
	rec = httptest.NewRecorder()
	app.handleSettingsJellyfinTest(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("bad key status = %d, want 502", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "wrong-key") {
		t.Fatalf("error response leaked API key")
	}

	emptyApp := &App{}
	req = httptest.NewRequest(http.MethodPost, "/api/settings/jellyfin/test", nil)
	rec = httptest.NewRecorder()
	emptyApp.handleSettingsJellyfinTest(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty config status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Jellyfin URL or API key not saved") {
		t.Fatalf("unexpected empty config error body: %s", rec.Body.String())
	}
}

func TestTriggerJellyfinRefreshAndDebounce(t *testing.T) {
	resetJellyfinRefreshState()
	t.Cleanup(resetJellyfinRefreshState)

	expectedKey := "jf-refresh-key-999"
	expectedAuth := `MediaBrowser Token="` + expectedKey + `"`
	var hits atomic.Int32
	done := make(chan struct{}, 4)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/Library/Refresh" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Emby-Token") != expectedKey || r.Header.Get("Authorization") != expectedAuth {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusNoContent)
		done <- struct{}{}
	}))
	defer srv.Close()

	app := &App{
		cfg: Config{
			JellyfinEnabled: true,
			JellyfinURL:     " " + srv.URL + "/ ",
			JellyfinAPIKey:  " " + expectedKey + " ",
		},
	}

	app.triggerJellyfinRefresh("test-1")
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Jellyfin refresh request")
	}

	app.triggerJellyfinRefresh("test-2-debounced")
	time.Sleep(150 * time.Millisecond)

	if got := hits.Load(); got != 1 {
		t.Fatalf("expected 1 debounced refresh hit, got %d", got)
	}
}
