package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"github.com/anacrolix/torrent/types"
)

const stagingTmpDirName = ".simpletorrent_tmp"

// resolveStagingDir returns a temporary staging directory on the exact same
// filesystem/volume as destPath so finalization is an O(1) atomic rename.
func resolveStagingDir(destPath, infoHash string) string {
	cleaned := filepath.Clean(strings.TrimSpace(destPath))
	resolved := evalSymlinksNearest(cleaned)

	parts := strings.Split(strings.TrimPrefix(resolved, string(filepath.Separator)), string(filepath.Separator))
	if len(parts) >= 2 && parts[0] == "share" && parts[1] != "" {
		volRoot := filepath.Join(string(filepath.Separator), "share", parts[1])
		return filepath.Join(volRoot, stagingTmpDirName, infoHash)
	}

	if shareRoot := strings.TrimSpace(fsShareRoot); shareRoot != "" {
		shareRootResolved := evalSymlinksNearest(shareRoot)
		if isWithinRoot(shareRootResolved, resolved) && resolved != shareRootResolved {
			if rel, err := filepath.Rel(shareRootResolved, resolved); err == nil && rel != "." {
				segs := strings.Split(rel, string(filepath.Separator))
				if len(segs) > 0 && segs[0] != "" && segs[0] != ".." {
					volRoot := filepath.Join(shareRootResolved, segs[0])
					return filepath.Join(volRoot, stagingTmpDirName, infoHash)
				}
			}
		}
	}

	volRoot := filepath.Dir(resolved)
	if volRoot == "" || volRoot == "." {
		volRoot = filepath.Dir(cleaned)
	}
	return filepath.Join(volRoot, stagingTmpDirName, infoHash)
}

// evalSymlinksNearest resolves symlinks on path, or on its nearest existing
// ancestor if path does not yet exist, re-appending the non-existent suffix.
func evalSymlinksNearest(path string) string {
	cleaned := filepath.Clean(path)
	if r, err := filepath.EvalSymlinks(cleaned); err == nil {
		return r
	}
	cur := cleaned
	var tail []string
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return cleaned
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			parts := append([]string{r}, tail...)
			return filepath.Join(parts...)
		}
	}
}

// isPayloadPresentInDest checks if all files described by info already exist
// in destPath with matching byte lengths (avoiding staging for re-added/seeded torrents).
func isPayloadPresentInDest(destPath string, info *metainfo.Info) bool {
	if info == nil || destPath == "" {
		return false
	}
	files := info.UpvertedFiles()
	if len(files) == 0 {
		return false
	}
	if !info.IsDir() {
		p := filepath.Join(destPath, info.BestName())
		st, err := os.Stat(p)
		return err == nil && !st.IsDir() && st.Size() == info.Length
	}
	baseDir := filepath.Join(destPath, info.BestName())
	for _, f := range files {
		rel := append([]string{baseDir}, f.BestPath()...)
		p := filepath.Join(rel...)
		st, err := os.Stat(p)
		if err != nil || st.IsDir() || st.Size() != f.Length {
			return false
		}
	}
	return true
}

// prepareDownloadStorage decides whether to attach a new torrent to a same-volume
// staging directory or directly to destPath.
func (a *App) prepareDownloadStorage(destPath, infoHash string, info *metainfo.Info) (storageDir string, stagingPath string, movedToFinal bool) {
	a.mu.RLock()
	enabled := a.cfg.TempStagingEnabled
	a.mu.RUnlock()

	if !enabled || infoHash == "" || isPayloadPresentInDest(destPath, info) {
		return destPath, "", isPayloadPresentInDest(destPath, info)
	}
	stageDir := resolveStagingDir(destPath, infoHash)
	if err := os.MkdirAll(stageDir, 0755); err != nil {
		log.Printf("[STAGING] Failed to create staging dir %s, falling back to dest %s: %v", stageDir, destPath, err)
		return destPath, "", false
	}
	return stageDir, stageDir, false
}

// isTorrentSelectedComplete returns true when 100% of selected files are downloaded.
func isTorrentSelectedComplete(t *torrent.Torrent, excluded []int) bool {
	if t == nil || t.Info() == nil {
		return false
	}
	files := t.Files()
	if len(files) == 0 {
		return false
	}
	skip := make(map[int]bool, len(excluded))
	for _, idx := range excluded {
		skip[idx] = true
	}
	selectedCount := 0
	for i, f := range files {
		if skip[i] {
			continue
		}
		selectedCount++
		if f.BytesCompleted() < f.Length() {
			return false
		}
	}
	return selectedCount > 0
}

// moveStagingContents moves every top-level file/folder in stagingDir into destPath
// using atomic os.Rename (with directory merging and EXDEV streaming-copy fallback),
// then removes the empty stagingDir.
func moveStagingContents(stagingDir, destPath string) error {
	if err := os.MkdirAll(destPath, 0775); err != nil {
		return err
	}
	entries, err := os.ReadDir(stagingDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		src := filepath.Join(stagingDir, entry.Name())
		dst := filepath.Join(destPath, entry.Name())
		if err := movePathWithMerge(src, dst); err != nil {
			return err
		}
	}
	if err := os.Remove(stagingDir); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func movePathWithMerge(src, dst string) error {
	srcInfo, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if dstInfo, err := os.Lstat(dst); err == nil {
		if srcInfo.IsDir() && dstInfo.IsDir() {
			children, err := os.ReadDir(src)
			if err != nil {
				return err
			}
			for _, child := range children {
				if err := movePathWithMerge(filepath.Join(src, child.Name()), filepath.Join(dst, child.Name())); err != nil {
					return err
				}
			}
			return os.Remove(src)
		}
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
	}

	err = os.Rename(src, dst)
	if err == nil {
		return nil
	}
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := copyPathStreaming(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func copyPathStreaming(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyPathStreaming(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

// finalizeStagedTorrent atomically moves a completed staged torrent to its final
// destination and re-attaches it to the client pointing at destPath.
func (a *App) finalizeStagedTorrent(ih string) {
	a.movingMu.Lock()
	if a.moving == nil {
		a.moving = make(map[string]bool)
	}
	if a.moving[ih] {
		a.movingMu.Unlock()
		return
	}
	a.moving[ih] = true
	a.movingMu.Unlock()

	defer func() {
		a.movingMu.Lock()
		delete(a.moving, ih)
		a.movingMu.Unlock()
	}()

	a.mu.RLock()
	meta := a.saved[ih]
	if meta == nil || meta.StagingPath == "" || meta.MovedToFinal {
		a.mu.RUnlock()
		return
	}
	metaCopy := *meta
	metaCopy.ExcludedFiles = append([]int(nil), meta.ExcludedFiles...)
	destPath := strings.TrimSpace(metaCopy.DestPath)
	if destPath == "" {
		destPath = a.cfg.Categories[metaCopy.Category]
	}
	if destPath == "" {
		destPath = a.cfg.Categories["General"]
	}
	a.mu.RUnlock()

	var target *torrent.Torrent
	for _, t := range a.client.Torrents() {
		if t.InfoHash().HexString() == ih {
			target = t
			break
		}
	}
	if target == nil || !isTorrentSelectedComplete(target, metaCopy.ExcludedFiles) {
		return
	}

	var infoBytes []byte
	var trackers [][]string
	infoHash := target.InfoHash()
	if target.Info() != nil {
		mi := target.Metainfo()
		infoBytes = mi.InfoBytes
		trackers = mi.UpvertedAnnounceList()
	}

	target.Drop()

	if err := moveStagingContents(metaCopy.StagingPath, destPath); err != nil {
		log.Printf("[STAGING] Failed moving %s from %s to %s: %v", ih, metaCopy.StagingPath, destPath, err)
		a.reattachTorrent(ih, metaCopy, metaCopy.StagingPath, infoHash, infoBytes, trackers)
		return
	}

	a.mu.Lock()
	if cur, ok := a.saved[ih]; ok {
		cur.StagingPath = ""
		cur.MovedToFinal = true
	}
	a.mu.Unlock()
	a.saveState()

	a.reattachTorrent(ih, metaCopy, destPath, infoHash, infoBytes, trackers)
	log.Printf("[STAGING] Finalized %s into %s", ih, destPath)
	a.triggerJellyfinRefresh("staged-complete:" + ih)
}

func (a *App) reattachTorrent(ih string, meta SavedTorrent, storagePath string, infoHash metainfo.Hash, infoBytes []byte, trackers [][]string) {
	spec := &torrent.TorrentSpec{
		InfoHash:  infoHash,
		InfoBytes: infoBytes,
		Trackers:  trackers,
		Storage:   storage.NewFile(storagePath),
	}
	if meta.TorrentFile != "" {
		if mi, err := metainfo.LoadFromFile(meta.TorrentFile); err == nil {
			spec.InfoHash = mi.HashInfoBytes()
			spec.InfoBytes = mi.InfoBytes
			spec.Trackers = mi.UpvertedAnnounceList()
		}
	} else if len(infoBytes) == 0 && meta.MagnetURI != "" {
		if mSpec, err := torrent.TorrentSpecFromMagnetUri(meta.MagnetURI); err == nil {
			mSpec.Storage = storage.NewFile(storagePath)
			spec = mSpec
		}
	}
	if meta.Paused {
		spec.DisallowDataDownload = true
		spec.DisallowDataUpload = true
	}

	newT, _, err := a.client.AddTorrentSpec(spec)
	if err != nil {
		log.Printf("[STAGING] Failed to re-attach %s at %s: %v", ih, storagePath, err)
		return
	}
	exclCopy := append([]int(nil), meta.ExcludedFiles...)
	paused := meta.Paused
	go func() {
		select {
		case <-newT.GotInfo():
		case <-newT.Closed():
			return
		}
		if !paused {
			newT.DownloadAll()
		}
		if len(exclCopy) > 0 {
			applyFileSelection(newT, exclCopy)
		}
	}()
}

// isVideoFilePath returns true for common streamable video containers whose
// trailing index/moov atoms benefit from early download in sequential mode.
func isVideoFilePath(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".mp4", ".mkv", ".m4v", ".mov":
		return true
	default:
		return false
	}
}

// applySequentialPriorities configures piece priorities for sequential playback
// or resets incomplete selected pieces back to normal priority when disabled.
func applySequentialPriorities(t *torrent.Torrent, enabled bool) {
	if t == nil || t.Info() == nil {
		return
	}
	files := t.Files()
	if len(files) == 0 {
		return
	}

	seen := make(map[int]bool)
	var incomplete []int
	var videoFiles []*torrent.File

	for _, f := range files {
		if f.Priority() == types.PiecePriorityNone {
			continue
		}
		if enabled && isVideoFilePath(f.Path()) {
			videoFiles = append(videoFiles, f)
		}
		begin := f.BeginPieceIndex()
		end := f.EndPieceIndex()
		for idx := begin; idx < end; idx++ {
			if seen[idx] {
				continue
			}
			seen[idx] = true
			st := t.PieceState(idx)
			if st.Complete || st.Priority == types.PiecePriorityNone {
				continue
			}
			incomplete = append(incomplete, idx)
		}
	}

	if !enabled {
		for _, idx := range incomplete {
			t.Piece(idx).SetPriority(types.PiecePriorityNormal)
		}
		return
	}

	for pos, idx := range incomplete {
		switch {
		case pos < 3:
			t.Piece(idx).SetPriority(types.PiecePriorityNow)
		case pos < 8:
			t.Piece(idx).SetPriority(types.PiecePriorityNext)
		case pos < 20:
			t.Piece(idx).SetPriority(types.PiecePriorityReadahead)
		default:
			t.Piece(idx).SetPriority(types.PiecePriorityNormal)
		}
	}

	for _, f := range videoFiles {
		begin := f.BeginPieceIndex()
		end := f.EndPieceIndex()
		for idx := end - 1; idx >= begin; idx-- {
			st := t.PieceState(idx)
			if !st.Complete && st.Priority != types.PiecePriorityNone {
				t.Piece(idx).SetPriority(types.PiecePriorityNow)
				break
			}
		}
	}
}

func (a *App) handleSettingsStaging(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		enabled := a.cfg.TempStagingEnabled
		a.mu.RUnlock()
		_ = json.NewEncoder(w).Encode(map[string]bool{
			"temp_staging_enabled": enabled,
		})

	case http.MethodPost:
		var req struct {
			TempStagingEnabled *bool `json:"temp_staging_enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		if req.TempStagingEnabled != nil {
			a.cfg.TempStagingEnabled = *req.TempStagingEnabled
		}
		enabled := a.cfg.TempStagingEnabled
		a.mu.Unlock()

		if err := a.saveConfig(); err != nil {
			http.Error(w, "Failed to save config", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]bool{
			"temp_staging_enabled": enabled,
		})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleToggleSequential(w http.ResponseWriter, r *http.Request, ih string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Sequential bool `json:"sequential"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var target *torrent.Torrent
	for _, t := range a.client.Torrents() {
		if t.InfoHash().HexString() == ih {
			target = t
			break
		}
	}
	if target == nil {
		http.Error(w, "Torrent not found", http.StatusNotFound)
		return
	}

	a.mu.Lock()
	if meta := a.saved[ih]; meta != nil {
		meta.Sequential = req.Sequential
	}
	a.mu.Unlock()
	a.saveState()

	applySequentialPriorities(target, req.Sequential)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"info_hash":  ih,
		"sequential": req.Sequential,
	})
}

func (a *App) startStagingAndSeqWorker() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			var toFinalize []string
			var toNotifyComplete []string
			var toSequential []*torrent.Torrent

			a.mu.RLock()
			for _, t := range a.client.Torrents() {
				ih := t.InfoHash().HexString()
				if _, isStaged := a.staged[ih]; isStaged {
					continue
				}
				meta := a.saved[ih]
				if meta == nil {
					continue
				}
				complete := isTorrentSelectedComplete(t, meta.ExcludedFiles)
				if meta.StagingPath != "" && !meta.MovedToFinal && complete {
					toFinalize = append(toFinalize, ih)
					continue
				}
				if meta.StagingPath == "" && !meta.MovedToFinal && complete {
					toNotifyComplete = append(toNotifyComplete, ih)
					continue
				}
				if meta.Sequential && !meta.Paused && !complete && t.Info() != nil {
					toSequential = append(toSequential, t)
				}
			}
			a.mu.RUnlock()

			if len(toNotifyComplete) > 0 {
				a.mu.Lock()
				for _, ih := range toNotifyComplete {
					if cur, ok := a.saved[ih]; ok {
						cur.MovedToFinal = true
					}
				}
				a.mu.Unlock()
				a.saveState()
				for _, ih := range toNotifyComplete {
					a.triggerJellyfinRefresh("complete:" + ih)
				}
			}
			for _, ih := range toFinalize {
				go a.finalizeStagedTorrent(ih)
			}
			for _, t := range toSequential {
				applySequentialPriorities(t, true)
			}
		}
	}()
}
