package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

type StagedTorrent struct {
	InfoHash    string
	MagnetURI   string
	Category    string
	DestPath    string
	CreatedAt   time.Time
	LastTouched time.Time
}

type inspectFileDTO struct {
	Index int    `json:"index"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
}

func (a *App) startStagedReaper() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cutoff := time.Now().Add(-30 * time.Minute)
			var expired []*torrent.Torrent
			a.mu.Lock()
			for ih, st := range a.staged {
				if st.LastTouched.Before(cutoff) {
					for _, t := range a.client.Torrents() {
						if t.InfoHash().HexString() == ih {
							expired = append(expired, t)
							break
						}
					}
					delete(a.staged, ih)
				}
			}
			a.mu.Unlock()
			for _, t := range expired {
				log.Printf("[STAGING] Dropping abandoned staged magnet %s", t.InfoHash().HexString())
				t.Drop()
			}
		}
	}()
}

func (a *App) isStaged(ih string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	_, ok := a.staged[ih]
	return ok
}

func buildTorrentFileDTOs(t *torrent.Torrent, skip map[int]bool) []TorrentFileDTO {
	if t.Info() == nil {
		return []TorrentFileDTO{}
	}
	files := t.Files()
	out := make([]TorrentFileDTO, 0, len(files))
	for i, f := range files {
		sz := f.Length()
		pct := 0.0
		if sz > 0 {
			pct = (float64(f.BytesCompleted()) / float64(sz)) * 100
		}
		out = append(out, TorrentFileDTO{
			Index:    i,
			Path:     f.DisplayPath(),
			Size:     sz,
			Progress: pct,
			Selected: !skip[i],
		})
	}
	return out
}

func inspectMetaInfo(mi *metainfo.MetaInfo) (map[string]any, error) {
	info, err := mi.UnmarshalInfo()
	if err != nil {
		return nil, fmt.Errorf("invalid torrent info dictionary: %w", err)
	}
	upverted := info.UpvertedFiles()
	files := make([]inspectFileDTO, 0, len(upverted))
	var totalBytes int64
	for i, fi := range upverted {
		p := fi.DisplayPath(&info)
		if p == "" {
			p = info.BestName()
		}
		files = append(files, inspectFileDTO{
			Index: i,
			Path:  p,
			Size:  fi.Length,
		})
		totalBytes += fi.Length
	}
	if totalBytes == 0 && info.TotalLength() > 0 {
		totalBytes = info.TotalLength()
	}
	return map[string]any{
		"info_hash":   mi.HashInfoBytes().HexString(),
		"name":        info.BestName(),
		"total_bytes": totalBytes,
		"file_count":  len(files),
		"files":       files,
	}, nil
}

func (a *App) handleInspect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	const maxTorrentSize = 10 << 20
	var rawBytes []byte
	ct := strings.ToLower(r.Header.Get("Content-Type"))

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(maxTorrentSize); err != nil {
			http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
			return
		}
		file, _, err := r.FormFile("torrent")
		if err != nil {
			http.Error(w, "Missing 'torrent' file field", http.StatusBadRequest)
			return
		}
		defer file.Close()
		rawBytes, err = io.ReadAll(io.LimitReader(file, maxTorrentSize+1))
		if err != nil || len(rawBytes) > maxTorrentSize {
			http.Error(w, "Torrent file too large or unreadable", http.StatusBadRequest)
			return
		}
	} else {
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || strings.TrimSpace(req.URL) == "" {
			http.Error(w, "Provide a 'torrent' file upload or JSON { \"url\": \"...\" }", http.StatusBadRequest)
			return
		}
		httpClient := &http.Client{Timeout: 15 * time.Second}
		dlReq, err := http.NewRequest(http.MethodGet, strings.TrimSpace(req.URL), nil)
		if err != nil {
			http.Error(w, "Invalid URL", http.StatusBadRequest)
			return
		}
		dlReq.Header.Set("User-Agent", "Transmission/4.0.5")
		resp, err := httpClient.Do(dlReq)
		if err != nil {
			http.Error(w, "Failed to fetch torrent URL: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			http.Error(w, fmt.Sprintf("Upstream returned HTTP %d", resp.StatusCode), http.StatusBadGateway)
			return
		}
		rawBytes, err = io.ReadAll(io.LimitReader(resp.Body, maxTorrentSize+1))
		if err != nil || len(rawBytes) > maxTorrentSize {
			http.Error(w, "Fetched torrent exceeds 10 MB limit", http.StatusBadRequest)
			return
		}
	}

	mi, err := metainfo.Load(bytes.NewReader(rawBytes))
	if err != nil {
		http.Error(w, "Invalid .torrent file: "+err.Error(), http.StatusBadRequest)
		return
	}
	payload, err := inspectMetaInfo(mi)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *App) handleStageMagnet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Magnet   string `json:"magnet"`
		Category string `json:"category"`
		DestPath string `json:"dest_path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	magnet := strings.TrimSpace(req.Magnet)
	if magnet == "" {
		http.Error(w, "Magnet link is required", http.StatusBadRequest)
		return
	}

	stagedCat := strings.TrimSpace(req.Category)
	stagedDest := strings.TrimSpace(req.DestPath)
	if stagedDest != "" {
		cleanDest, matchedCat, err := a.resolveDestination(stagedCat, stagedDest)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		stagedDest = cleanDest
		if stagedCat == "" && matchedCat != "" {
			stagedCat = matchedCat
		}
	}

	mSpec, err := torrent.TorrentSpecFromMagnetUri(magnet)
	if err != nil {
		http.Error(w, "Invalid magnet link: "+err.Error(), http.StatusBadRequest)
		return
	}
	ih := mSpec.InfoHash.HexString()

	a.mu.Lock()
	_, alreadySaved := a.saved[ih]
	_, alreadyStaged := a.staged[ih]
	a.mu.Unlock()

	if alreadySaved {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":     "Torrent already exists",
			"info_hash": ih,
		})
		return
	}

	if !alreadyStaged {
		for _, existing := range a.client.Torrents() {
			if existing.InfoHash().HexString() == ih {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error":     "Torrent already exists",
					"info_hash": ih,
				})
				return
			}
		}
	}

	mSpec.DisallowDataDownload = true
	mSpec.DisallowDataUpload = true
	mSpec.DeferStorageOpen = true

	t, _, err := a.client.AddTorrentSpec(mSpec)
	if err != nil {
		http.Error(w, "Failed to stage magnet: "+err.Error(), http.StatusInternalServerError)
		return
	}

	now := time.Now()
	cat := stagedCat
	if cat == "" {
		cat = "General"
	}

	a.mu.Lock()
	a.staged[ih] = &StagedTorrent{
		InfoHash:    ih,
		MagnetURI:   magnet,
		Category:    cat,
		DestPath:    stagedDest,
		CreatedAt:   now,
		LastTouched: now,
	}
	a.mu.Unlock()

	name := t.Name()
	if name == "" {
		name = mSpec.DisplayName
	}
	if name == "" {
		name = ih
	}

	stats := t.Stats()
	metaReady := t.Info() != nil
	files := buildTorrentFileDTOs(t, map[int]bool{})

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"info_hash":      ih,
		"name":           name,
		"metadata_ready": metaReady,
		"peers":          stats.ActivePeers + stats.PendingPeers,
		"files":          files,
	})
}

func (a *App) resolveDestination(category, destPath string) (string, string, error) {
	rawCat := strings.TrimSpace(category)
	cat := rawCat
	if cat == "" {
		cat = "General"
	}
	if strings.TrimSpace(destPath) != "" {
		cleanReal, matchedCat, _, err := a.validatePathInRoots(destPath)
		if err != nil {
			return "", cat, err
		}
		st, err := os.Stat(cleanReal)
		if err != nil || !st.IsDir() {
			return "", cat, fmt.Errorf("destination path must be an existing directory")
		}
		if matchedCat != "" && rawCat == "" {
			cat = matchedCat
		}
		return cleanReal, cat, nil
	}
	catsMap := a.categoriesSnapshot()
	dest, ok := catsMap[cat]
	if !ok || strings.TrimSpace(dest) == "" {
		cat = "General"
		dest = strings.TrimSpace(catsMap["General"])
	}
	if dest == "" {
		return "", cat, fmt.Errorf("no destination directory configured")
	}
	return dest, cat, nil
}

func (a *App) handleCommitStaged(w http.ResponseWriter, r *http.Request, ih string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Category                 string `json:"category"`
		DestPath                 string `json:"dest_path"`
		Excluded                 []int  `json:"excluded"`
		Start                    *bool  `json:"start"`
		Sequential               bool   `json:"sequential"`
		AllowBackgroundIfPending bool   `json:"allow_background_if_pending"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	shouldStart := true
	if req.Start != nil {
		shouldStart = *req.Start
	}

	a.mu.RLock()
	st, ok := a.staged[ih]
	a.mu.RUnlock()
	if !ok {
		http.Error(w, "Staged torrent not found", http.StatusNotFound)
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
		http.Error(w, "Torrent not found in engine", http.StatusNotFound)
		return
	}

	cat := req.Category
	if cat == "" {
		cat = st.Category
	}
	destRaw := req.DestPath
	if destRaw == "" {
		destRaw = st.DestPath
	}
	resolvedDest, finalCat, err := a.resolveDestination(cat, destRaw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err := os.MkdirAll(resolvedDest, 0775); err != nil {
		http.Error(w, "Failed to prepare destination directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if target.Info() == nil && !req.AllowBackgroundIfPending {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "Metadata not ready yet",
		})
		return
	}

	savedItem := &SavedTorrent{
		InfoHash:      ih,
		Category:      finalCat,
		DestPath:      resolvedDest,
		MagnetURI:     st.MagnetURI,
		Paused:        !shouldStart,
		Sequential:    req.Sequential,
		ExcludedFiles: append([]int(nil), req.Excluded...),
	}

	if target.Info() != nil {
		storageDir, stagePath, moved := a.prepareDownloadStorage(resolvedDest, ih, target.Info())
		savedItem.StagingPath = stagePath
		savedItem.MovedToFinal = moved

		if err := target.OpenStorage(r.Context(), storage.NewFile(storageDir)); err != nil {
			http.Error(w, "Failed to open storage: "+err.Error(), http.StatusInternalServerError)
			return
		}
		a.mu.Lock()
		delete(a.staged, ih)
		a.saved[ih] = savedItem
		a.mu.Unlock()
		a.saveState()

		if shouldStart {
			target.AllowDataDownload()
			target.AllowDataUpload()
			target.DownloadAll()
		}
		applyFileSelection(target, savedItem.ExcludedFiles)
		if shouldStart && savedItem.Sequential {
			applySequentialPriorities(target, true)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":     "ok",
			"info_hash":  ih,
			"dest_path":  resolvedDest,
			"sequential": savedItem.Sequential,
		})
		return
	}

	storageDir, stagePath, moved := a.prepareDownloadStorage(resolvedDest, ih, nil)
	savedItem.StagingPath = stagePath
	savedItem.MovedToFinal = moved

	a.mu.Lock()
	delete(a.staged, ih)
	a.saved[ih] = savedItem
	a.mu.Unlock()
	a.saveState()

	exclCopy := append([]int(nil), savedItem.ExcludedFiles...)
	seqEnabled := savedItem.Sequential
	go func(tor *torrent.Torrent, dest string, start bool, excl []int, seq bool) {
		select {
		case <-tor.GotInfo():
		case <-tor.Closed():
			return
		}
		if err := tor.OpenStorage(context.Background(), storage.NewFile(dest)); err != nil {
			log.Printf("[STAGING] Background OpenStorage failed for %s: %v", tor.InfoHash().HexString(), err)
			return
		}
		if start {
			tor.AllowDataDownload()
			tor.AllowDataUpload()
			tor.DownloadAll()
		}
		if len(excl) > 0 {
			applyFileSelection(tor, excl)
		}
		if start && seq {
			applySequentialPriorities(tor, true)
		}
	}(target, storageDir, shouldStart, exclCopy, seqEnabled)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":           "ok",
		"info_hash":        ih,
		"dest_path":        resolvedDest,
		"sequential":       savedItem.Sequential,
		"pending_metadata": true,
	})
}

func (a *App) handleDeleteStaged(w http.ResponseWriter, r *http.Request, ih string) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	_, ok := a.staged[ih]
	if ok {
		delete(a.staged, ih)
	}
	a.mu.Unlock()
	if !ok {
		http.Error(w, "Staged torrent not found", http.StatusNotFound)
		return
	}

	for _, t := range a.client.Torrents() {
		if t.InfoHash().HexString() == ih {
			t.Drop()
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
