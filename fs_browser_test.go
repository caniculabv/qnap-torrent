package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
)

func newTestAppWithRoots(t *testing.T) (*App, string, string) {
	t.Helper()
	base := t.TempDir()
	moviesRoot := filepath.Join(base, "Multimedia")
	evilSibling := filepath.Join(base, "MultimediaEvil")
	outsideDir := filepath.Join(base, "Outside")
	for _, d := range []string{moviesRoot, evilSibling, outsideDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	app := &App{
		cfg: Config{
			DataDir: base,
			Categories: map[string]string{
				"Filme": moviesRoot,
			},
		},
		saved:  make(map[string]*SavedTorrent),
		staged: make(map[string]*StagedTorrent),
	}
	return app, moviesRoot, evilSibling
}

func TestValidatePathInRootsSecurity(t *testing.T) {
	app, moviesRoot, evilSibling := newTestAppWithRoots(t)

	sub := filepath.Join(moviesRoot, "SciFi")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(evilSibling, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	symlinkEscape := filepath.Join(moviesRoot, "escape_link")
	if err := os.Symlink(evilSibling, symlinkEscape); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"valid root", moviesRoot, false},
		{"valid nested", sub, false},
		{"traversal dotdot", filepath.Join(moviesRoot, "..", "MultimediaEvil"), true},
		{"sibling prefix trick", evilSibling, true},
		{"symlink escape", symlinkEscape, true},
		{"null byte", moviesRoot + "\x00", true},
		{"relative path", "SciFi", true},
		{"empty path", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := app.validatePathInRoots(tc.path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validatePathInRoots(%q) err=%v, wantErr=%v", tc.path, err, tc.wantErr)
			}
		})
	}
}

func TestFsListAndMkdir(t *testing.T) {
	app, moviesRoot, _ := newTestAppWithRoots(t)

	subA := filepath.Join(moviesRoot, "betaDir")
	subB := filepath.Join(moviesRoot, "AlphaDir")
	if err := os.MkdirAll(filepath.Join(subA, "child1"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(subB, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moviesRoot, ".hidden"), []byte("h"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moviesRoot, "zeta.mkv"), []byte("12345"), 0644); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/fs/list?path="+moviesRoot, nil)
	rec := httptest.NewRecorder()
	app.handleFsList(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("handleFsList status=%d body=%s", rec.Code, rec.Body.String())
	}

	var listResp struct {
		Path     string    `json:"path"`
		Parent   string    `json:"parent"`
		CanGoUp  bool      `json:"can_go_up"`
		Entries  []fsEntry `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if listResp.CanGoUp || listResp.Parent != "" {
		t.Fatalf("expected can_go_up=false and parent=\"\" at root, got %+v", listResp)
	}
	if len(listResp.Entries) != 3 {
		t.Fatalf("expected 3 visible entries, got %d: %+v", len(listResp.Entries), listResp.Entries)
	}
	if listResp.Entries[0].Name != "AlphaDir" || listResp.Entries[1].Name != "betaDir" || listResp.Entries[2].Name != "zeta.mkv" {
		t.Fatalf("unexpected sort order: %+v", listResp.Entries)
	}
	if listResp.Entries[1].ItemCount != 1 {
		t.Fatalf("expected betaDir item_count=1, got %d", listResp.Entries[1].ItemCount)
	}

	reqNested := httptest.NewRequest(http.MethodGet, "/api/fs/list?path="+subA, nil)
	recNested := httptest.NewRecorder()
	app.handleFsList(recNested, reqNested)
	if recNested.Code != http.StatusOK {
		t.Fatalf("nested list failed: %d", recNested.Code)
	}
	var nestedResp struct {
		CanGoUp bool   `json:"can_go_up"`
		Parent  string `json:"parent"`
	}
	_ = json.Unmarshal(recNested.Body.Bytes(), &nestedResp)
	if !nestedResp.CanGoUp || nestedResp.Parent == "" {
		t.Fatalf("expected can_go_up=true in nested dir, got %+v", nestedResp)
	}

	mkBody, _ := json.Marshal(map[string]string{"parent_path": moviesRoot, "name": "Season 5"})
	mkReq := httptest.NewRequest(http.MethodPost, "/api/fs/mkdir", bytes.NewReader(mkBody))
	mkRec := httptest.NewRecorder()
	app.handleFsMkdir(mkRec, mkReq)
	if mkRec.Code != http.StatusCreated {
		t.Fatalf("mkdir expected 201, got %d: %s", mkRec.Code, mkRec.Body.String())
	}

	dupReq := httptest.NewRequest(http.MethodPost, "/api/fs/mkdir", bytes.NewReader(mkBody))
	dupRec := httptest.NewRecorder()
	app.handleFsMkdir(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("duplicate mkdir expected 409, got %d", dupRec.Code)
	}

	for _, badName := range []string{"", ".", "..", "a/b", "a\\b", "bad\nname", ".qpkg", ".simpletorrent_tmp", "@Recycle", "lost+found", ".DS_Store"} {
		badBody, _ := json.Marshal(map[string]string{"parent_path": moviesRoot, "name": badName})
		badReq := httptest.NewRequest(http.MethodPost, "/api/fs/mkdir", bytes.NewReader(badBody))
		badRec := httptest.NewRecorder()
		app.handleFsMkdir(badRec, badReq)
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("bad folder name %q expected 400, got %d", badName, badRec.Code)
		}
	}
}

func setupSyntheticNAS(t *testing.T) (app *App, shareRoot string, vols map[string]string) {
	t.Helper()
	base := t.TempDir()
	shareRoot = filepath.Join(base, "share")
	if err := os.MkdirAll(shareRoot, 0755); err != nil {
		t.Fatal(err)
	}

	vols = make(map[string]string)
	for _, name := range []string{"CACHEDEV1_DATA", "CACHEDEV2_DATA", "MD0_DATA", "ZFS1_DATA"} {
		vp := filepath.Join(shareRoot, name)
		if err := os.MkdirAll(vp, 0755); err != nil {
			t.Fatal(err)
		}
		realVP, err := filepath.EvalSymlinks(vp)
		if err != nil {
			t.Fatal(err)
		}
		vols[name] = realVP
	}

	filmeDir := filepath.Join(vols["CACHEDEV1_DATA"], "Filme")
	mediaDir := filepath.Join(vols["CACHEDEV1_DATA"], "Media")
	archiveDir := filepath.Join(vols["CACHEDEV2_DATA"], "Archive")
	disabledDir := filepath.Join(vols["CACHEDEV2_DATA"], "DisabledShare")
	backupsDir := filepath.Join(vols["MD0_DATA"], "Backups")
	zfsDir := filepath.Join(vols["ZFS1_DATA"], "Projects")
	for _, d := range []string{filmeDir, mediaDir, archiveDir, disabledDir, backupsDir, zfsDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, junk := range []string{".qpkg", ".@__thumb", ".simpletorrent_tmp", "@Recycle", "lost+found", ".DS_Store"} {
		jp := filepath.Join(vols["CACHEDEV1_DATA"], junk)
		if junk == ".DS_Store" {
			if err := os.WriteFile(jp, []byte("ds"), 0644); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.MkdirAll(filepath.Join(jp, "inner"), 0755); err != nil {
				t.Fatal(err)
			}
		}
	}

	if err := os.Symlink(vols["CACHEDEV1_DATA"], filepath.Join(shareRoot, "CACHEDEV9_DATA")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(mediaDir, filepath.Join(shareRoot, "Media")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(mediaDir, filepath.Join(shareRoot, "MediaAlias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(archiveDir, filepath.Join(shareRoot, "ArchiveLink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(vols["CACHEDEV2_DATA"], filepath.Join(shareRoot, "VolRootAlias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(vols["CACHEDEV1_DATA"], "@Recycle"), filepath.Join(shareRoot, "RecycleLink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(vols["CACHEDEV1_DATA"], ".qpkg"), filepath.Join(shareRoot, "QpkgLink")); err != nil {
		t.Fatal(err)
	}

	smbConf := filepath.Join(base, "smb.conf")
	smbContent := strings.Join([]string{
		"# global comment",
		"; semicolon comment",
		"[global]",
		"workgroup = WORKGROUP",
		"path = " + vols["CACHEDEV1_DATA"],
		"",
		"[printers]",
		"path = /var/spool/samba",
		"",
		"[print$]",
		"path = " + mediaDir,
		"",
		"[homes]",
		"path = " + mediaDir,
		"",
		"[homes-internal]",
		"path = " + mediaDir,
		"",
		"[.hidden]",
		"path = " + mediaDir,
		"",
		"[@Recycle]",
		"path = " + filepath.Join(vols["CACHEDEV1_DATA"], "@Recycle"),
		"",
		"[Media]",
		"path = " + mediaDir,
		"",
		"[DisabledShare]",
		"path = " + disabledDir,
		"available = no",
		"",
		"[ZfsProjects]",
		`path = "` + zfsDir + `"`,
		"available = yes",
		"",
		"[Backups]",
		"path = " + backupsDir,
		"",
		"[JunkShare]",
		"path = " + filepath.Join(vols["CACHEDEV1_DATA"], ".qpkg"),
		"",
	}, "\n")
	if err := os.WriteFile(smbConf, []byte(smbContent), 0644); err != nil {
		t.Fatal(err)
	}

	origShareRoot := fsShareRoot
	origSMBConf := fsSMBConfPath
	fsShareRoot = shareRoot
	fsSMBConfPath = smbConf
	t.Cleanup(func() {
		fsShareRoot = origShareRoot
		fsSMBConfPath = origSMBConf
	})

	app = &App{
		cfg: Config{
			DataDir: base,
			Categories: map[string]string{
				"Filme": filmeDir,
			},
		},
		saved:  make(map[string]*SavedTorrent),
		staged: make(map[string]*StagedTorrent),
	}
	return app, shareRoot, vols
}

func TestFsRootsTopologyDiscovery(t *testing.T) {
	app, shareRoot, vols := setupSyntheticNAS(t)

	req := httptest.NewRequest(http.MethodGet, "/api/fs/roots", nil)
	rec := httptest.NewRecorder()
	app.handleFsRoots(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("handleFsRoots status=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Roots         []fsRootInfo       `json:"roots"`
		Categories    map[string]string  `json:"categories"`
		Volumes       []StorageVolumeDTO `json:"volumes"`
		Shares        []fsRootInfo       `json:"shares"`
		CategoryRoots []fsRootInfo       `json:"category_roots"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode roots json: %v", err)
	}

	if len(resp.Volumes) != 4 {
		t.Fatalf("expected 4 distinct volumes (deduplicating CACHEDEV9_DATA symlink), got %d: %+v", len(resp.Volumes), resp.Volumes)
	}
	volByLabel := make(map[string]StorageVolumeDTO)
	for _, v := range resp.Volumes {
		volByLabel[v.Label] = v
		if v.Kind != "volume" || v.Path == "" || v.FreeSpaceBytes != v.FreeBytes || v.TotalBytes == 0 {
			t.Fatalf("invalid volume DTO: %+v", v)
		}
		if v.Categories == nil {
			t.Fatalf("expected non-nil categories slice for volume %s", v.Label)
		}
	}
	for _, expected := range []string{"CACHEDEV1_DATA", "CACHEDEV2_DATA", "MD0_DATA", "ZFS1_DATA"} {
		if _, ok := volByLabel[expected]; !ok {
			t.Fatalf("missing expected volume %s in %+v", expected, resp.Volumes)
		}
	}
	if len(volByLabel["CACHEDEV1_DATA"].Categories) != 1 || volByLabel["CACHEDEV1_DATA"].Categories[0] != "Filme" {
		t.Fatalf("expected CACHEDEV1_DATA categories=[Filme], got %+v", volByLabel["CACHEDEV1_DATA"].Categories)
	}
	if len(volByLabel["CACHEDEV2_DATA"].Categories) != 0 {
		t.Fatalf("expected CACHEDEV2_DATA categories=[], got %+v", volByLabel["CACHEDEV2_DATA"].Categories)
	}

	shareByName := make(map[string]fsRootInfo)
	sharePaths := make(map[string]bool)
	for _, sh := range resp.Shares {
		if sharePaths[sh.Path] {
			t.Fatalf("duplicate share canonical path %s in %+v", sh.Path, resp.Shares)
		}
		sharePaths[sh.Path] = true
		shareByName[sh.Label] = sh
		if sh.Kind != "share" || sh.Category != sh.Label || sh.Name != sh.Label || sh.FreeSpaceBytes != sh.FreeBytes || sh.TotalBytes == 0 {
			t.Fatalf("invalid share DTO: %+v", sh)
		}
	}
	for _, want := range []string{"ArchiveLink", "Backups", "Media", "ZfsProjects"} {
		if _, ok := shareByName[want]; !ok {
			t.Fatalf("missing expected share %q in %+v", want, resp.Shares)
		}
	}
	for _, forbid := range []string{"MediaAlias", "DisabledShare", "global", "printers", "print$", "homes", "homes-internal", ".hidden", "@Recycle", "JunkShare", "RecycleLink", "QpkgLink", "VolRootAlias"} {
		if _, ok := shareByName[forbid]; ok {
			t.Fatalf("unexpected excluded share %q present in %+v", forbid, resp.Shares)
		}
	}
	if shareByName["Media"].SharePath != filepath.Join(shareRoot, "Media") {
		t.Fatalf("expected Media share_path %s, got %s", filepath.Join(shareRoot, "Media"), shareByName["Media"].SharePath)
	}
	if shareByName["Media"].Volume != "CACHEDEV1_DATA" {
		t.Fatalf("expected Media volume CACHEDEV1_DATA, got %s", shareByName["Media"].Volume)
	}
	if shareByName["ArchiveLink"].Volume != "CACHEDEV2_DATA" {
		t.Fatalf("expected ArchiveLink volume CACHEDEV2_DATA, got %s", shareByName["ArchiveLink"].Volume)
	}
	if shareByName["ZfsProjects"].Path != filepath.Join(vols["ZFS1_DATA"], "Projects") {
		t.Fatalf("expected ZfsProjects path inside ZFS1_DATA, got %+v", shareByName["ZfsProjects"])
	}

	if len(resp.CategoryRoots) != 1 || resp.CategoryRoots[0].Category != "Filme" || resp.CategoryRoots[0].Kind != "category" || resp.CategoryRoots[0].Volume != "CACHEDEV1_DATA" {
		t.Fatalf("unexpected category_roots: %+v", resp.CategoryRoots)
	}

	seenRootPath := make(map[string]bool)
	for _, rt := range resp.Roots {
		if seenRootPath[rt.Path] {
			t.Fatalf("duplicate path %s in roots: %+v", rt.Path, resp.Roots)
		}
		seenRootPath[rt.Path] = true
		if rt.FreeSpaceBytes != rt.FreeBytes || rt.TotalBytes == 0 || rt.Volume == "" || rt.Kind == "" {
			t.Fatalf("incomplete root DTO: %+v", rt)
		}
	}
	if !seenRootPath[vols["CACHEDEV2_DATA"]] {
		t.Fatalf("expected CACHEDEV2_DATA volume root in roots")
	}
}

func TestFsListJunkFilteringDirsFilesAndSecurity(t *testing.T) {
	app, _, vols := setupSyntheticNAS(t)
	vol1 := vols["CACHEDEV1_DATA"]
	vol2 := vols["CACHEDEV2_DATA"]

	if err := os.WriteFile(filepath.Join(vol1, "readme.txt"), []byte("hello world"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc", filepath.Join(vol1, "etc_escape")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(vol1, ".qpkg"), filepath.Join(vol1, "qpkg_alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(vol1, "nonexistent_target"), filepath.Join(vol1, "broken_link")); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/fs/list?path="+vol1, nil)
	rec := httptest.NewRecorder()
	app.handleFsList(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list vol1 status=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Path           string    `json:"path"`
		Parent         string    `json:"parent"`
		CanGoUp        bool      `json:"can_go_up"`
		Volume         string    `json:"volume"`
		FreeSpaceBytes int64     `json:"free_space_bytes"`
		FreeBytes      int64     `json:"free_bytes"`
		TotalBytes     int64     `json:"total_bytes"`
		Entries        []fsEntry `json:"entries"`
		Dirs           []fsEntry `json:"dirs"`
		Files          []fsEntry `json:"files"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode list json: %v", err)
	}
	if resp.Volume != "CACHEDEV1_DATA" || resp.CanGoUp || resp.Parent != "" {
		t.Fatalf("unexpected volume root metadata: %+v", resp)
	}
	if resp.FreeSpaceBytes != resp.FreeBytes || resp.TotalBytes == 0 {
		t.Fatalf("invalid disk stats in list response: %+v", resp)
	}
	if len(resp.Dirs) != 2 || resp.Dirs[0].Name != "Filme" || resp.Dirs[1].Name != "Media" {
		t.Fatalf("expected only [Filme, Media] dirs, got %+v", resp.Dirs)
	}
	for _, d := range resp.Dirs {
		if !d.IsDir || d.Writable == nil || !*d.Writable || d.ModTime == "" || d.SizeBytes != 0 {
			t.Fatalf("unexpected dir entry metadata: %+v", d)
		}
	}
	if len(resp.Files) != 1 || resp.Files[0].Name != "readme.txt" || resp.Files[0].SizeBytes != 11 || resp.Files[0].ModTime == "" || resp.Files[0].IsDir {
		t.Fatalf("expected only readme.txt file, got %+v", resp.Files)
	}
	if len(resp.Entries) != 3 {
		t.Fatalf("expected 3 entries (2 dirs + 1 file), got %+v", resp.Entries)
	}

	for _, blocked := range []string{
		"/etc/passwd",
		filepath.Join(vol1, "..", "..", "etc"),
		filepath.Join(vol1, ".qpkg"),
		filepath.Join(vol1, ".qpkg", "inner"),
		filepath.Join(vol1, ".simpletorrent_tmp"),
		filepath.Join(vol1, "@Recycle"),
		filepath.Join(vol1, "lost+found"),
		filepath.Join(vol1, "etc_escape"),
		filepath.Join(vol1, "qpkg_alias"),
	} {
		bReq := httptest.NewRequest(http.MethodGet, "/api/fs/list?path="+blocked, nil)
		bRec := httptest.NewRecorder()
		app.handleFsList(bRec, bReq)
		if bRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for blocked path %q, got %d (%s)", blocked, bRec.Code, bRec.Body.String())
		}
	}

	mkBody, _ := json.Marshal(map[string]string{"parent_path": vol2, "name": "CustomFolder"})
	mkReq := httptest.NewRequest(http.MethodPost, "/api/fs/mkdir", bytes.NewReader(mkBody))
	mkRec := httptest.NewRecorder()
	app.handleFsMkdir(mkRec, mkReq)
	if mkRec.Code != http.StatusCreated {
		t.Fatalf("mkdir on vol2 expected 201, got %d: %s", mkRec.Code, mkRec.Body.String())
	}
	var created fsEntry
	if err := json.Unmarshal(mkRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Writable == nil || !*created.Writable || created.ModTime == "" || created.Name != "CustomFolder" {
		t.Fatalf("unexpected mkdir response: %+v", created)
	}
}

func makeTestTorrentBytes(t *testing.T, info metainfo.Info) []byte {
	t.Helper()
	infoBytes, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	mi := metainfo.MetaInfo{
		InfoBytes: infoBytes,
	}
	var buf bytes.Buffer
	if err := mi.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestInspectTorrentStateless(t *testing.T) {
	app, _, _ := newTestAppWithRoots(t)
	dummyPiece := sha1.Sum([]byte("piece0"))

	singleBytes := makeTestTorrentBytes(t, metainfo.Info{
		PieceLength: 16384,
		Pieces:      dummyPiece[:],
		Name:        "movie.mkv",
		Length:      1048576,
	})

	multiBytes := makeTestTorrentBytes(t, metainfo.Info{
		PieceLength: 16384,
		Pieces:      dummyPiece[:],
		Name:        "Season 1",
		Files: []metainfo.FileInfo{
			{Length: 1000, Path: []string{"ep1.mkv"}},
			{Length: 2500, Path: []string{"Extras", "ep2.mkv"}},
		},
	})

	runInspect := func(raw []byte) map[string]any {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, err := mw.CreateFormFile("torrent", "test.torrent")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write(raw)
		_ = mw.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/torrents/inspect", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		app.handleInspect(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("inspect status=%d body=%s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	sOut := runInspect(singleBytes)
	if int(sOut["file_count"].(float64)) != 1 || int64(sOut["total_bytes"].(float64)) != 1048576 {
		t.Fatalf("unexpected single-file inspect response: %+v", sOut)
	}
	sFiles := sOut["files"].([]any)
	if sFiles[0].(map[string]any)["path"] != "movie.mkv" {
		t.Fatalf("unexpected single-file path: %+v", sFiles[0])
	}

	mOut := runInspect(multiBytes)
	if int(mOut["file_count"].(float64)) != 2 || int64(mOut["total_bytes"].(float64)) != 3500 {
		t.Fatalf("unexpected multi-file inspect response: %+v", mOut)
	}
	mFiles := mOut["files"].([]any)
	p0 := mFiles[0].(map[string]any)["path"].(string)
	p1 := mFiles[1].(map[string]any)["path"].(string)
	if !strings.Contains(p0, "ep1.mkv") || !strings.Contains(p1, "ep2.mkv") {
		t.Fatalf("unexpected multi-file paths: %q, %q", p0, p1)
	}
}
