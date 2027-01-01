package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestTurtleModeLimiterAndBurstSafety(t *testing.T) {
	base := t.TempDir()
	cfgPath := filepath.Join(base, "config.json")
	dlLim := rate.NewLimiter(rate.Inf, minLimiterBurst)
	ulLim := rate.NewLimiter(rate.Inf, minLimiterBurst)

	app := &App{
		cfg: Config{
			DataDir:            base,
			TurtleEnabled:      false,
			TurtleDownloadKBps: 5120,
			TurtleUploadKBps:   128,
		},
		configPath: cfgPath,
		dlLimiter:  dlLim,
		ulLimiter:  ulLim,
	}

	app.applyTurtleLimits()
	if dlLim.Limit() != rate.Inf || ulLim.Limit() != rate.Inf {
		t.Fatalf("expected rate.Inf when disabled, got dl=%v ul=%v", dlLim.Limit(), ulLim.Limit())
	}

	body := []byte(`{"turtle_enabled":true,"turtle_download_kbps":200,"turtle_upload_kbps":0}`)
	req := httptest.NewRequest(http.MethodPost, "/api/settings/limits", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	app.handleSettingsLimits(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings/limits status=%d body=%s", rec.Code, rec.Body.String())
	}

	if dlLim.Limit() != rate.Limit(200*1024) {
		t.Fatalf("expected dl limit %v, got %v", rate.Limit(200*1024), dlLim.Limit())
	}
	if dlLim.Burst() < minLimiterBurst {
		t.Fatalf("expected dl burst >= %d, got %d", minLimiterBurst, dlLim.Burst())
	}
	if !dlLim.AllowN(time.Now(), 32*1024) {
		t.Fatalf("burst must support 32 KiB peer chunks")
	}
	if ulLim.Limit() != rate.Inf {
		t.Fatalf("expected ul limit rate.Inf when kbps=0, got %v", ulLim.Limit())
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("expected atomic config.json to be written: %v", err)
	}
	var saved Config
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("invalid saved config.json: %v", err)
	}
	if !saved.TurtleEnabled || saved.TurtleDownloadKBps != 200 || saved.TurtleUploadKBps != 0 {
		t.Fatalf("unexpected persisted turtle config: %+v", saved)
	}

	negBody := []byte(`{"turtle_enabled":false,"turtle_download_kbps":-50,"turtle_upload_kbps":99999999}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/settings/limits", bytes.NewReader(negBody))
	rec2 := httptest.NewRecorder()
	app.handleSettingsLimits(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("POST clamp status=%d", rec2.Code)
	}
	if app.cfg.TurtleDownloadKBps != 0 || app.cfg.TurtleUploadKBps != maxTurtleKBps {
		t.Fatalf("expected clamped values 0 and %d, got %d and %d", maxTurtleKBps, app.cfg.TurtleDownloadKBps, app.cfg.TurtleUploadKBps)
	}
	if dlLim.Limit() != rate.Inf || ulLim.Limit() != rate.Inf {
		t.Fatalf("expected rate.Inf after disabling turtle mode")
	}
}

func TestTrackerURLSanitization(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "query passkey stripped",
			in:   "https://tracker.example.org/announce?passkey=deadbeef1234567890&auth=xyz",
			want: "https://tracker.example.org/announce",
		},
		{
			name: "32 char hex path token redacted",
			in:   "https://filelist.io/0123456789abcdef0123456789abcdef/announce",
			want: "https://filelist.io/[redacted]/announce",
		},
		{
			name: "udp tracker unchanged",
			in:   "udp://tracker.opentrackr.org:1337/announce",
			want: "udp://tracker.opentrackr.org:1337/announce",
		},
		{
			name: "userinfo and fragment stripped",
			in:   "http://user:secret@tracker.test:8080/announce#frag",
			want: "http://tracker.test:8080/announce",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeTrackerURL(tc.in)
			if got != tc.want {
				t.Fatalf("sanitizeTrackerURL(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestMultiVolumeStorageCalculation(t *testing.T) {
	base := t.TempDir()
	dirA := filepath.Join(base, "Filme")
	dirB := filepath.Join(base, "Seriale")
	if err := os.MkdirAll(dirA, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirB, 0755); err != nil {
		t.Fatal(err)
	}

	app := &App{
		cfg: Config{
			DataDir: base,
			Categories: map[string]string{
				"Filme":   dirA,
				"Seriale": dirB,
			},
		},
	}

	vols := app.getStorageVolumes()
	if len(vols) != 1 {
		t.Fatalf("expected 1 deduplicated volume for temp dir, got %d: %+v", len(vols), vols)
	}
	v := vols[0]
	if v.TotalBytes == 0 || v.FreeBytes > v.TotalBytes || v.UsedPercent < 0 || v.UsedPercent > 100 {
		t.Fatalf("invalid volume stats: %+v", v)
	}
	if len(v.Categories) != 2 || v.Categories[0] != "Filme" || v.Categories[1] != "Seriale" {
		t.Fatalf("expected sorted categories [Filme Seriale], got %+v", v.Categories)
	}

	hint, label := extractVolumeHintAndLabel("/share/CACHEDEV2_DATA/Multimedia/Filme")
	if hint != "/share/CACHEDEV2_DATA" || label != "CACHEDEV2_DATA" {
		t.Fatalf("unexpected share label extraction: hint=%q label=%q", hint, label)
	}
}
