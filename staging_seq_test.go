package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveStagingDirSameVolume(t *testing.T) {
	hash := "abcdef0123456789abcdef0123456789abcdef01"

	cases := []struct {
		name     string
		destPath string
		want     string
	}{
		{
			name:     "QNAP CACHEDEV2_DATA",
			destPath: "/share/CACHEDEV2_DATA/Filme",
			want:     filepath.Join("/share/CACHEDEV2_DATA", ".simpletorrent_tmp", hash),
		},
		{
			name:     "QNAP CACHEDEV1_DATA nested",
			destPath: "/share/CACHEDEV1_DATA/Seriale/Season 1",
			want:     filepath.Join("/share/CACHEDEV1_DATA", ".simpletorrent_tmp", hash),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveStagingDir(tc.destPath, hash)
			if got != tc.want {
				t.Fatalf("resolveStagingDir(%q, %q) = %q; want %q", tc.destPath, hash, got, tc.want)
			}
		})
	}

	tmpBase := t.TempDir()
	dest := filepath.Join(tmpBase, "Downloads")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatalf("mkdir dest: %v", err)
	}
	got := resolveStagingDir(dest, hash)
	resolvedBase, err := filepath.EvalSymlinks(tmpBase)
	if err != nil {
		resolvedBase = tmpBase
	}
	want := filepath.Join(resolvedBase, ".simpletorrent_tmp", hash)
	if got != want {
		t.Fatalf("fallback resolveStagingDir(%q) = %q; want %q", dest, got, want)
	}
}

func TestMoveStagingContentsSingleFile(t *testing.T) {
	root := t.TempDir()
	stagingDir := filepath.Join(root, ".simpletorrent_tmp", "hash1")
	destDir := filepath.Join(root, "Filme")
	if err := os.MkdirAll(stagingDir, 0755); err != nil {
		t.Fatalf("mkdir staging: %v", err)
	}

	payload := []byte("movie-bytes-payload")
	if err := os.WriteFile(filepath.Join(stagingDir, "movie.mkv"), payload, 0644); err != nil {
		t.Fatalf("write payload: %v", err)
	}

	if err := moveStagingContents(stagingDir, destDir); err != nil {
		t.Fatalf("moveStagingContents failed: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(destDir, "movie.mkv"))
	if err != nil {
		t.Fatalf("read moved file: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("moved payload mismatch: got %q, want %q", string(got), string(payload))
	}
	if _, err := os.Stat(stagingDir); !os.IsNotExist(err) {
		t.Fatalf("expected stagingDir %s to be removed, stat err = %v", stagingDir, err)
	}
}

func TestMoveStagingContentsMultiFileAndMerge(t *testing.T) {
	root := t.TempDir()
	stagingDir := filepath.Join(root, ".simpletorrent_tmp", "hash2")
	destDir := filepath.Join(root, "Seriale")

	srcFolder := filepath.Join(stagingDir, "Show.S01")
	if err := os.MkdirAll(filepath.Join(srcFolder, "Subs"), 0755); err != nil {
		t.Fatalf("mkdir srcFolder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcFolder, "ep1.mkv"), []byte("ep1-data"), 0644); err != nil {
		t.Fatalf("write ep1: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcFolder, "Subs", "ep1.srt"), []byte("sub1"), 0644); err != nil {
		t.Fatalf("write sub: %v", err)
	}

	existingFolder := filepath.Join(destDir, "Show.S01")
	if err := os.MkdirAll(existingFolder, 0755); err != nil {
		t.Fatalf("mkdir existing target folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(existingFolder, "existing.nfo"), []byte("keep-me"), 0644); err != nil {
		t.Fatalf("write existing file: %v", err)
	}

	if err := moveStagingContents(stagingDir, destDir); err != nil {
		t.Fatalf("moveStagingContents failed: %v", err)
	}

	for path, want := range map[string]string{
		filepath.Join(destDir, "Show.S01", "ep1.mkv"):         "ep1-data",
		filepath.Join(destDir, "Show.S01", "Subs", "ep1.srt"): "sub1",
		filepath.Join(destDir, "Show.S01", "existing.nfo"):    "keep-me",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("expected file %s to exist: %v", path, err)
		}
		if string(data) != want {
			t.Fatalf("file %s = %q; want %q", path, string(data), want)
		}
	}

	if _, err := os.Stat(stagingDir); !os.IsNotExist(err) {
		t.Fatalf("expected stagingDir %s to be removed, stat err = %v", stagingDir, err)
	}
}

func TestConfigTempStagingDefaultTrue(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"port":8095,"data_dir":"`+dir+`"}`), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg := loadOrCreateConfig(cfgPath)
	if !cfg.TempStagingEnabled {
		t.Fatalf("expected TempStagingEnabled default true when unset in config.json")
	}

	if err := os.WriteFile(cfgPath, []byte(`{"port":8095,"data_dir":"`+dir+`","temp_staging_enabled":false}`), 0600); err != nil {
		t.Fatalf("write config false: %v", err)
	}
	cfgFalse := loadOrCreateConfig(cfgPath)
	if cfgFalse.TempStagingEnabled {
		t.Fatalf("expected TempStagingEnabled false when explicitly false in config.json")
	}
}
