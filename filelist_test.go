package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
)

func TestParseFileListItemsFlexible(t *testing.T) {
	raw := `[
		{
			"id": 12345,
			"name": "Example.Movie.2025.1080p",
			"category": "Filme HD",
			"size": 5368709120,
			"seeders": 42,
			"leechers": 3,
			"times_completed": 100,
			"freeleech": 1,
			"doubleup": 0,
			"internal": true,
			"imdb": "tt1234567",
			"upload_date": "2026-01-01 12:00:00",
			"small_description": "x264 DTS",
			"download_link": "https://filelist.io/download.php?id=12345&passkey=SUPER_SECRET_PASSKEY"
		},
		{
			"id": "67890",
			"name": "Example.Show.S01",
			"category": "Seriale HD",
			"size": "1073741824",
			"seeders": "15",
			"leechers": "2",
			"times_completed": "50",
			"freeleech": "1",
			"doubleup": true,
			"internal": "0",
			"imdb": null,
			"upload_date": "2026-01-02 08:30:00",
			"small_description": null
		}
	]`

	items, err := parseFileListItems([]byte(raw))
	if err != nil {
		t.Fatalf("parseFileListItems failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.ID != 12345 || first.SizeBytes != 5368709120 || first.Seeders != 42 || first.Leechers != 3 || first.TimesCompleted != 100 {
		t.Fatalf("unexpected numeric fields for first item: %+v", first)
	}
	if !first.Freeleech || first.DoubleUp || !first.Internal {
		t.Fatalf("unexpected bool fields for first item: %+v", first)
	}

	second := items[1]
	if second.ID != 67890 || second.SizeBytes != 1073741824 || second.Seeders != 15 || second.Leechers != 2 || second.TimesCompleted != 50 {
		t.Fatalf("unexpected numeric fields for second item: %+v", second)
	}
	if !second.Freeleech || !second.DoubleUp || second.Internal {
		t.Fatalf("unexpected bool fields for second item: %+v", second)
	}
	if second.IMDb != "" || second.SmallDescription != "" {
		t.Fatalf("expected empty strings for null fields, got imdb=%q desc=%q", second.IMDb, second.SmallDescription)
	}

	encoded, err := json.Marshal(items)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if strings.Contains(string(encoded), "SUPER_SECRET_PASSKEY") || strings.Contains(string(encoded), "download_link") {
		t.Fatalf("normalized output leaked secret or download_link: %s", string(encoded))
	}
}

func TestFileListIMDbAutoDetection(t *testing.T) {
	cases := []struct {
		query    string
		wantType string
	}{
		{"tt0133093", "imdb"},
		{"tt12345678", "imdb"},
		{"Matrix", "name"},
		{"ttabc", "name"},
		{"tt12345 1080p", "name"},
	}

	for _, tc := range cases {
		q := url.Values{}
		q.Set("mode", "search")
		q.Set("q", tc.query)
		params, _, err := buildFileListBrowseParams(q, "user", "pass123")
		if err != nil {
			t.Fatalf("query %q failed: %v", tc.query, err)
		}
		if got := params.Get("type"); got != tc.wantType {
			t.Errorf("query %q: got type=%q, want %q", tc.query, got, tc.wantType)
		}
		if got := params.Get("action"); got != "search-torrents" {
			t.Errorf("query %q: got action=%q, want search-torrents", tc.query, got)
		}
	}
}

func TestFileListPasskeyRedaction(t *testing.T) {
	const secret = "MY_ULTRA_SECRET_PASSKEY_987654"
	origAPI := fileListAPIBaseURL
	defer func() {
		fileListAPIBaseURL = origAPI
		fileListBrowseCache.clear()
	}()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("query") {
		case "errcase":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Access denied for passkey ` + secret + `"}`))
			return
		case "ratecase":
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"Rate limit reached for ` + secret + `"}`))
			return
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":1,"name":"Test Release","category":"Filme","size":100,"seeders":5,"leechers":1,"times_completed":10,"freeleech":1,"doubleup":0,"internal":0,"imdb":"tt0000001","upload_date":"2026-01-01","small_description":"ok","download_link":"https://filelist.io/download.php?id=1&passkey=` + secret + `"}]`))
		}
	}))
	defer srv.Close()

	fileListAPIBaseURL = srv.URL
	fileListBrowseCache.clear()

	app := &App{
		configPath: filepath.Join(t.TempDir(), "config.json"),
		cfg: Config{
			FileListUsername: "tester",
			FileListPasskey:  secret,
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/settings/filelist", nil)
	rec := httptest.NewRecorder()
	app.handleSettingsFileList(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("settings GET status=%d, want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("settings GET leaked passkey: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/filelist/browse?mode=latest", nil)
	rec = httptest.NewRecorder()
	app.handleFileListBrowse(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("browse latest status=%d, want 200, body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secret) || strings.Contains(rec.Body.String(), "download_link") {
		t.Fatalf("browse latest leaked passkey or download_link: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/filelist/browse?mode=search&q=errcase", nil)
	rec = httptest.NewRecorder()
	app.handleFileListBrowse(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("browse errcase status=%d, want 403, body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("browse errcase leaked passkey: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/filelist/browse?mode=search&q=ratecase", nil)
	rec = httptest.NewRecorder()
	app.handleFileListBrowse(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("browse ratecase status=%d, want 429, body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("browse ratecase leaked passkey: %s", rec.Body.String())
	}
}

func makeOfflineTorrentClient(t *testing.T, dataDir string) *torrent.Client {
	t.Helper()
	cfg := torrent.NewDefaultClientConfig()
	cfg.DataDir = dataDir
	cfg.ListenPort = 0
	cfg.NoDHT = true
	cfg.DisablePEX = true
	cfg.DisableTrackers = true
	cfg.DisableIPv6 = true
	cfg.DisableWebseeds = true
	cfg.DisableWebtorrent = true
	client, err := torrent.NewClient(cfg)
	if err != nil {
		t.Fatalf("failed to create offline torrent client: %v", err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func makeFileListTestTorrent(t *testing.T, name string) []byte {
	t.Helper()
	piece := sha1.Sum([]byte("piece-" + name))
	info := metainfo.Info{
		PieceLength: 16384,
		Pieces:      piece[:],
		Name:        name,
		Length:      1024,
	}
	infoBytes, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	mi := metainfo.MetaInfo{InfoBytes: infoBytes}
	var buf bytes.Buffer
	if err := mi.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFileListLoadDestPathAndStaging(t *testing.T) {
	const secret = "TEST_FILELIST_PASSKEY_ONLY"
	base := t.TempDir()
	shareRoot := filepath.Join(base, "share")
	vol1 := filepath.Join(shareRoot, "CACHEDEV1_DATA")
	vol2 := filepath.Join(shareRoot, "CACHEDEV2_DATA")
	filmeDir := filepath.Join(vol1, "Filme")
	customDir := filepath.Join(vol2, "SomeCustomFolder")
	for _, d := range []string{filmeDir, customDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	realCustomDir, err := filepath.EvalSymlinks(customDir)
	if err != nil {
		t.Fatal(err)
	}
	realFilmeDir, err := filepath.EvalSymlinks(filmeDir)
	if err != nil {
		t.Fatal(err)
	}
	realVol2, err := filepath.EvalSymlinks(vol2)
	if err != nil {
		t.Fatal(err)
	}

	customShareLink := filepath.Join(shareRoot, "CustomShare")
	if err := os.Symlink(customDir, customShareLink); err != nil {
		t.Fatal(err)
	}

	origShareRoot := fsShareRoot
	origSMBConf := fsSMBConfPath
	origDL := fileListDownloadBaseURL
	fsShareRoot = shareRoot
	fsSMBConfPath = filepath.Join(base, "missing_smb.conf")
	t.Cleanup(func() {
		fsShareRoot = origShareRoot
		fsSMBConfPath = origSMBConf
		fileListDownloadBaseURL = origDL
	})

	tor1Bytes := makeFileListTestTorrent(t, "movie_custom.mkv")
	tor2Bytes := makeFileListTestTorrent(t, "movie_default.mkv")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("id") {
		case "101":
			_, _ = w.Write(tor1Bytes)
		case "102":
			_, _ = w.Write(tor2Bytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	fileListDownloadBaseURL = srv.URL

	dataDir := filepath.Join(base, "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatal(err)
	}
	client := makeOfflineTorrentClient(t, dataDir)
	app := &App{
		cfg: Config{
			DataDir:            dataDir,
			TempStagingEnabled: true,
			FileListUsername:   "tester",
			FileListPasskey:    secret,
			Categories: map[string]string{
				"Filme":   filmeDir,
				"General": filmeDir,
			},
		},
		client: client,
		saved:  make(map[string]*SavedTorrent),
		staged: make(map[string]*StagedTorrent),
	}

	bodyCustom := []byte(`{"id":101,"dest_path":"` + customDir + `","sequential":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/filelist/load", bytes.NewReader(bodyCustom))
	rec := httptest.NewRecorder()
	app.handleFileListLoad(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("custom dest_path load status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp1 struct {
		Status   string `json:"status"`
		InfoHash string `json:"info_hash"`
		Category string `json:"category"`
		DestPath string `json:"dest_path"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp1); err != nil {
		t.Fatal(err)
	}
	if resp1.DestPath != realCustomDir || resp1.Category != "CACHEDEV2_DATA" {
		t.Fatalf("unexpected custom load response: %+v (want dest=%s)", resp1, realCustomDir)
	}
	wantStage1 := filepath.Join(realVol2, stagingTmpDirName, resp1.InfoHash)
	if got := app.saved[resp1.InfoHash].StagingPath; got != wantStage1 {
		t.Fatalf("expected staging path %s, got %s", wantStage1, got)
	}

	bodyDefault := []byte(`{"id":102,"category":"Filme"}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/filelist/load", bytes.NewReader(bodyDefault))
	rec2 := httptest.NewRecorder()
	app.handleFileListLoad(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("default category load status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	var resp2 struct {
		InfoHash string `json:"info_hash"`
		Category string `json:"category"`
		DestPath string `json:"dest_path"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatal(err)
	}
	if resp2.Category != "Filme" || resp2.DestPath != filmeDir {
		t.Fatalf("expected fallback to Filme=%s, got %+v (real=%s)", filmeDir, resp2, realFilmeDir)
	}

	bodyBad := []byte(`{"id":103,"dest_path":"/etc"}`)
	req3 := httptest.NewRequest(http.MethodPost, "/api/filelist/load", bytes.NewReader(bodyBad))
	rec3 := httptest.NewRecorder()
	app.handleFileListLoad(rec3, req3)
	if rec3.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed dest_path /etc, got %d body=%s", rec3.Code, rec3.Body.String())
	}

	subLinkPath := filepath.Join(customShareLink, "Sub")
	hash := "0123456789abcdef0123456789abcdef01234567"
	gotStage := resolveStagingDir(subLinkPath, hash)
	wantStage := filepath.Join(realVol2, stagingTmpDirName, hash)
	if gotStage != wantStage {
		t.Fatalf("resolveStagingDir(%q) = %q; want %q", subLinkPath, gotStage, wantStage)
	}

	stageBody := []byte(`{"magnet":"magnet:?xt=urn:btih:` + hash + `&dn=test","dest_path":"/etc"}`)
	stageReq := httptest.NewRequest(http.MethodPost, "/api/torrents/stage", bytes.NewReader(stageBody))
	stageRec := httptest.NewRecorder()
	app.handleStageMagnet(stageRec, stageReq)
	if stageRec.Code != http.StatusForbidden {
		t.Fatalf("handleStageMagnet disallowed dest_path expected 403, got %d body=%s", stageRec.Code, stageRec.Body.String())
	}
}

func TestFileListSettingsRoutesAndMiddleware(t *testing.T) {
	const testDummyPasskey = "dummy-passkey-value-for-httptest-only"
	app := &App{
		configPath: filepath.Join(t.TempDir(), "config.json"),
		cfg:        Config{ApiToken: "dummy-api-token-for-test"},
	}
	handler := lanOnlyHTTP(app.buildHandler())

	payload := []byte(`{"username":"demo-user","passkey":"` + testDummyPasskey + `"}`)

	req1 := httptest.NewRequest(http.MethodPost, "/api/settings/filelist", bytes.NewReader(payload))
	req1.Header.Set("Content-Type", "application/json")
	req1.RemoteAddr = "192.168.1.50:54321"
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("POST /api/settings/filelist got %d, want 200, body=%s", rec1.Code, rec1.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodPost, "/SimpleTorrent/api/settings/filelist", bytes.NewReader(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.RemoteAddr = "127.0.0.1:54321"
	req2.Header.Set("X-Forwarded-For", "192.168.1.50")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("POST /SimpleTorrent/api/settings/filelist got %d, want 200, body=%s", rec2.Code, rec2.Body.String())
	}

	req3 := httptest.NewRequest(http.MethodPost, "/SimpleTorrent/api/settings/filelist/", bytes.NewReader(payload))
	req3.Header.Set("Content-Type", "application/json")
	req3.RemoteAddr = "127.0.0.1:54321"
	req3.Header.Set("X-Forwarded-For", "192.168.1.50")
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("POST /SimpleTorrent/api/settings/filelist/ got %d, want 200, body=%s", rec3.Code, rec3.Body.String())
	}

	reqGet := httptest.NewRequest(http.MethodGet, "/api/settings/filelist", nil)
	reqGet.RemoteAddr = "192.168.1.50:54321"
	recGet := httptest.NewRecorder()
	handler.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET /api/settings/filelist got %d, want 200, body=%s", recGet.Code, recGet.Body.String())
	}
	if strings.Contains(recGet.Body.String(), testDummyPasskey) {
		t.Fatalf("GET /api/settings/filelist leaked passkey")
	}
	var got struct {
		Username   string `json:"username"`
		HasPasskey bool   `json:"has_passkey"`
		Configured bool   `json:"configured"`
	}
	if err := json.Unmarshal(recGet.Body.Bytes(), &got); err != nil {
		t.Fatalf("GET /api/settings/filelist invalid JSON: %v", err)
	}
	if !got.HasPasskey || !got.Configured || got.Username != "demo-user" {
		t.Fatalf("GET /api/settings/filelist unexpected payload: %+v", got)
	}
}

func TestDoubleSlashAndProxyPathsNoRedirect(t *testing.T) {
	const testDummyPasskey = "dummy-passkey-double-slash-test"
	app := &App{
		configPath: filepath.Join(t.TempDir(), "config.json"),
		cfg:        Config{ApiToken: "dummy-api-token-for-test"},
	}
	handler := lanOnlyHTTP(app.buildHandler())
	payload := []byte(`{"username":"demo-user","passkey":"` + testDummyPasskey + `"}`)

	cases := []struct {
		name       string
		method     string
		target     string
		remoteAddr string
		xff        string
		body       []byte
	}{
		{name: "double_slash_torrents", method: http.MethodGet, target: "//api/torrents", remoteAddr: "127.0.0.1:12345"},
		{name: "double_slash_filelist_post", method: http.MethodPost, target: "//api/settings/filelist", remoteAddr: "127.0.0.1:12345", body: payload},
		{name: "prefix_double_slash_torrents", method: http.MethodGet, target: "/SimpleTorrent//api/torrents", remoteAddr: "127.0.0.1:12345", xff: "192.168.1.50"},
		{name: "prefix_filelist_proxied_lan", method: http.MethodPost, target: "/SimpleTorrent/api/settings/filelist", remoteAddr: "127.0.0.1:12345", xff: "192.168.1.50", body: payload},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			if tc.body != nil {
				req = httptest.NewRequest(tc.method, tc.target, bytes.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tc.method, tc.target, nil)
			}
			req.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				req.Header.Set("X-Forwarded-For", tc.xff)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s got status %d (Location=%q), want 200 OK, body=%s", tc.method, tc.target, rec.Code, rec.Header().Get("Location"), rec.Body.String())
			}
		})
	}
}
