package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/anacrolix/torrent"
	"golang.org/x/time/rate"
)

const (
	minLimiterBurst   = 256 * 1024
	maxTurtleKBps     = 1048576
	defaultTurtleDLKB = 5120
	defaultTurtleULKB = 1024
)

type StorageVolumeDTO struct {
	Label          string   `json:"label"`
	MountHint      string   `json:"mount_hint"`
	Path           string   `json:"path,omitempty"`
	Kind           string   `json:"kind,omitempty"`
	TotalBytes     uint64   `json:"total_bytes"`
	UsedBytes      uint64   `json:"used_bytes"`
	FreeBytes      uint64   `json:"free_bytes"`
	FreeSpaceBytes uint64   `json:"free_space_bytes"`
	UsedPercent    float64  `json:"used_percent"`
	Categories     []string `json:"categories"`
}

type TorrentDetailsDTO struct {
	InfoHash         string   `json:"info_hash"`
	Name             string   `json:"name"`
	Category         string   `json:"category"`
	DestPath         string   `json:"dest_path"`
	Status           string   `json:"status"`
	Progress         float64  `json:"progress"`
	DownloadSpeed    float64  `json:"download_speed"`
	UploadSpeed      float64  `json:"upload_speed"`
	EtaSeconds       int64    `json:"eta_seconds"`
	TotalBytes       int64    `json:"total_bytes"`
	BytesCompleted   int64    `json:"bytes_completed"`
	BytesReadData    int64    `json:"bytes_read_data"`
	BytesWrittenData int64    `json:"bytes_written_data"`
	ShareRatio       float64  `json:"share_ratio"`
	ActivePeers      int      `json:"active_peers"`
	ConnectedSeeders int      `json:"connected_seeders"`
	TotalPeers       int      `json:"total_peers"`
	PendingPeers     int      `json:"pending_peers"`
	HalfOpenPeers    int      `json:"half_open_peers"`
	NumPieces        int      `json:"num_pieces"`
	PiecesCompleted  int      `json:"pieces_completed"`
	PieceLength      int64    `json:"piece_length"`
	FileCount        int      `json:"file_count"`
	SelectedFiles    int      `json:"selected_files"`
	Sequential       bool     `json:"sequential"`
	Private          bool     `json:"private"`
	Trackers         []string `json:"trackers"`
}

func applyDirectionLimit(lim *rate.Limiter, enabled bool, kbps int) {
	if lim == nil {
		return
	}
	if !enabled || kbps <= 0 {
		lim.SetLimit(rate.Inf)
		lim.SetBurst(minLimiterBurst)
		return
	}
	bytesPerSec := kbps * 1024
	burst := bytesPerSec
	if burst < minLimiterBurst {
		burst = minLimiterBurst
	}
	lim.SetLimit(rate.Limit(bytesPerSec))
	lim.SetBurst(burst)
}

func (a *App) applyTurtleLimits() {
	a.mu.RLock()
	enabled := a.cfg.TurtleEnabled
	dl := a.cfg.TurtleDownloadKBps
	ul := a.cfg.TurtleUploadKBps
	dlLim := a.dlLimiter
	ulLim := a.ulLimiter
	a.mu.RUnlock()

	applyDirectionLimit(dlLim, enabled, dl)
	applyDirectionLimit(ulLim, enabled, ul)
}

func (a *App) saveConfig() error {
	a.mu.RLock()
	cfgCopy := a.cfg
	cfgPath := a.configPath
	a.mu.RUnlock()

	if cfgPath == "" {
		cfgPath = filepath.Join(cfgCopy.DataDir, "config.json")
	}
	data, err := json.MarshalIndent(cfgCopy, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(cfgPath)
	tmp, err := os.CreateTemp(dir, "config.*.json.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, cfgPath)
}

func clampTurtleKBps(v int) int {
	if v < 0 {
		return 0
	}
	if v > maxTurtleKBps {
		return maxTurtleKBps
	}
	return v
}

func (a *App) handleSettingsLimits(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		resp := map[string]any{
			"turtle_enabled":       a.cfg.TurtleEnabled,
			"turtle_download_kbps": a.cfg.TurtleDownloadKBps,
			"turtle_upload_kbps":   a.cfg.TurtleUploadKBps,
		}
		a.mu.RUnlock()
		_ = json.NewEncoder(w).Encode(resp)

	case http.MethodPost:
		var req struct {
			TurtleEnabled      *bool `json:"turtle_enabled"`
			TurtleDownloadKBps *int  `json:"turtle_download_kbps"`
			TurtleUploadKBps   *int  `json:"turtle_upload_kbps"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		if req.TurtleEnabled != nil {
			a.cfg.TurtleEnabled = *req.TurtleEnabled
		}
		if req.TurtleDownloadKBps != nil {
			a.cfg.TurtleDownloadKBps = clampTurtleKBps(*req.TurtleDownloadKBps)
		}
		if req.TurtleUploadKBps != nil {
			a.cfg.TurtleUploadKBps = clampTurtleKBps(*req.TurtleUploadKBps)
		}
		resp := map[string]any{
			"turtle_enabled":       a.cfg.TurtleEnabled,
			"turtle_download_kbps": a.cfg.TurtleDownloadKBps,
			"turtle_upload_kbps":   a.cfg.TurtleUploadKBps,
		}
		a.mu.Unlock()

		a.applyTurtleLimits()
		if err := a.saveConfig(); err != nil {
			http.Error(w, "Failed to save config", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(resp)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func extractVolumeHintAndLabel(realPath string) (mountHint string, label string) {
	cleaned := filepath.Clean(realPath)
	parts := strings.Split(strings.TrimPrefix(cleaned, string(filepath.Separator)), string(filepath.Separator))
	if len(parts) >= 2 && parts[0] == "share" && parts[1] != "" {
		return "/share/" + parts[1], parts[1]
	}
	base := filepath.Base(cleaned)
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = cleaned
	}
	return cleaned, base
}

func (a *App) getStorageVolumes() []StorageVolumeDTO {
	catsCopy := a.categoriesSnapshot()
	catNames := make([]string, 0, len(catsCopy))
	for k := range catsCopy {
		catNames = append(catNames, k)
	}
	sort.Strings(catNames)

	type volAccum struct {
		dto  StorageVolumeDTO
		cats map[string]bool
	}

	nasVols := discoverNASVolumes()
	byPath := make(map[string]*volAccum, len(nasVols))
	for _, nv := range nasVols {
		du, ok := statfsDiskUsage(nv.RealPath)
		if !ok {
			continue
		}
		byPath[nv.RealPath] = &volAccum{
			dto: StorageVolumeDTO{
				Label:          nv.Label,
				MountHint:      nv.MountHint,
				Path:           nv.RealPath,
				Kind:           "volume",
				TotalBytes:     du.TotalBytes,
				UsedBytes:      du.UsedBytes,
				FreeBytes:      du.FreeBytes,
				FreeSpaceBytes: du.FreeBytes,
				UsedPercent:    du.UsedPercent,
			},
			cats: make(map[string]bool),
		}
	}

	byFallbackKey := make(map[string]*volAccum)
	for _, cat := range catNames {
		raw := strings.TrimSpace(catsCopy[cat])
		if raw == "" {
			continue
		}
		abs, err := filepath.Abs(raw)
		if err != nil {
			continue
		}
		realPath, err := filepath.EvalSymlinks(abs)
		if err != nil {
			continue
		}
		info, err := os.Stat(realPath)
		if err != nil || !info.IsDir() {
			continue
		}

		if nv, ok := matchEnclosingVolume(realPath, nasVols); ok {
			if acc, exists := byPath[nv.RealPath]; exists {
				acc.cats[cat] = true
				continue
			}
		}

		var stat syscall.Statfs_t
		if err := syscall.Statfs(realPath, &stat); err != nil {
			continue
		}
		du, ok := statfsDiskUsage(realPath)
		if !ok {
			continue
		}

		mountHint, label := extractVolumeHintAndLabel(realPath)
		key := fmt.Sprintf("%v", stat.Fsid)
		if strings.HasPrefix(mountHint, "/share/") {
			key = mountHint + "|" + key
		}

		acc, exists := byFallbackKey[key]
		if !exists {
			acc = &volAccum{
				dto: StorageVolumeDTO{
					Label:          label,
					MountHint:      mountHint,
					Path:           realPath,
					Kind:           "volume",
					TotalBytes:     du.TotalBytes,
					UsedBytes:      du.UsedBytes,
					FreeBytes:      du.FreeBytes,
					FreeSpaceBytes: du.FreeBytes,
					UsedPercent:    du.UsedPercent,
				},
				cats: make(map[string]bool),
			}
			byFallbackKey[key] = acc
		}
		acc.cats[cat] = true
	}

	volumes := make([]StorageVolumeDTO, 0, len(byPath)+len(byFallbackKey))
	for _, acc := range byPath {
		cats := make([]string, 0, len(acc.cats))
		for c := range acc.cats {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		acc.dto.Categories = cats
		volumes = append(volumes, acc.dto)
	}
	for _, acc := range byFallbackKey {
		cats := make([]string, 0, len(acc.cats))
		for c := range acc.cats {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		acc.dto.Categories = cats
		volumes = append(volumes, acc.dto)
	}
	sort.Slice(volumes, func(i, j int) bool {
		if volumes[i].Label != volumes[j].Label {
			return volumes[i].Label < volumes[j].Label
		}
		return volumes[i].MountHint < volumes[j].MountHint
	})
	return volumes
}

func (a *App) handleSystemVolumes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, tempC := getNasTelemetry(a.cfg.DataDir)
	a.mu.RLock()
	enabled := a.cfg.TurtleEnabled
	dl := a.cfg.TurtleDownloadKBps
	ul := a.cfg.TurtleUploadKBps
	a.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"temp_c":               tempC,
		"volumes":              a.getStorageVolumes(),
		"turtle_enabled":       enabled,
		"turtle_download_kbps": dl,
		"turtle_upload_kbps":   ul,
	})
}

func isTokenSegment(seg string) bool {
	if len(seg) < 16 {
		return false
	}
	for _, ch := range seg {
		isAlphaNum := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || ch == '-'
		if !isAlphaNum {
			return false
		}
	}
	return true
}

func sanitizeTrackerURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.User = nil
	sanitizedPath := u.Path
	if sanitizedPath != "" {
		segs := strings.Split(sanitizedPath, "/")
		for i, seg := range segs {
			if isTokenSegment(seg) {
				segs[i] = "[redacted]"
			}
		}
		sanitizedPath = strings.Join(segs, "/")
	}
	return u.Scheme + "://" + u.Host + sanitizedPath
}

func (a *App) handleTorrentDetails(w http.ResponseWriter, r *http.Request, ih string) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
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

	now := time.Now()
	a.mu.Lock()
	meta := a.saved[ih]
	cat := "General"
	destPath := a.cfg.Categories["General"]
	paused := false
	sequential := false
	exclCount := 0
	if meta != nil {
		cat = meta.Category
		paused = meta.Paused
		sequential = meta.Sequential
		exclCount = len(meta.ExcludedFiles)
		if meta.DestPath != "" {
			destPath = meta.DestPath
		} else if d := a.cfg.Categories[cat]; d != "" {
			destPath = d
		}
	}

	var totalBytes, doneBytes, pieceLength int64
	var numPieces, fileCount, selectedFiles int
	var isPrivate bool
	if info := target.Info(); info != nil {
		totalBytes = target.Length()
		doneBytes = target.BytesCompleted()
		numPieces = target.NumPieces()
		pieceLength = info.PieceLength
		isPrivate = info.Private != nil && *info.Private
		fileCount = len(target.Files())
		selectedFiles = fileCount - exclCount
		if selectedFiles < 0 {
			selectedFiles = 0
		}
	}

	stats := target.Stats()
	curRead := stats.BytesReadUsefulData.Int64()
	curWritten := stats.BytesWrittenData.Int64()
	var dlSpeed, ulSpeed float64
	if prev, ok := a.prevBytes[ih]; ok {
		dt := now.Sub(prev.at).Seconds()
		if dt > 0 {
			dlSpeed = float64(curRead-prev.read) / dt
			ulSpeed = float64(curWritten-prev.written) / dt
		}
	}
	if dlSpeed < 0 {
		dlSpeed = 0
	}
	if ulSpeed < 0 {
		ulSpeed = 0
	}
	a.mu.Unlock()

	progress := 0.0
	if totalBytes > 0 {
		progress = (float64(doneBytes) / float64(totalBytes)) * 100
	}
	status := "Downloading"
	if paused {
		status = "Paused"
		dlSpeed = 0
		ulSpeed = 0
	} else if totalBytes > 0 && doneBytes >= totalBytes {
		if ulSpeed > 1024 {
			status = "Seeding"
		} else {
			status = "Done"
		}
	}
	var eta int64
	if dlSpeed > 0 && totalBytes > doneBytes {
		eta = int64(float64(totalBytes-doneBytes) / dlSpeed)
	}

	denom := doneBytes
	if denom < 1 {
		denom = 1
	}
	shareRatio := float64(curWritten) / float64(denom)

	mi := target.Metainfo()
	seenTrackers := make(map[string]bool)
	trackers := make([]string, 0)
	for _, tier := range mi.UpvertedAnnounceList() {
		for _, rawURL := range tier {
			sanitized := sanitizeTrackerURL(rawURL)
			if sanitized != "" && !seenTrackers[sanitized] {
				seenTrackers[sanitized] = true
				trackers = append(trackers, sanitized)
			}
		}
	}

	name := target.Name()
	if name == "" {
		name = ih
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(TorrentDetailsDTO{
		InfoHash:         ih,
		Name:             name,
		Category:         cat,
		DestPath:         destPath,
		Status:           status,
		Progress:         progress,
		DownloadSpeed:    dlSpeed,
		UploadSpeed:      ulSpeed,
		EtaSeconds:       eta,
		TotalBytes:       totalBytes,
		BytesCompleted:   doneBytes,
		BytesReadData:    curRead,
		BytesWrittenData: curWritten,
		ShareRatio:       shareRatio,
		ActivePeers:      stats.ActivePeers,
		ConnectedSeeders: stats.ConnectedSeeders,
		TotalPeers:       stats.TotalPeers,
		PendingPeers:     stats.PendingPeers,
		HalfOpenPeers:    stats.HalfOpenPeers,
		NumPieces:        numPieces,
		PiecesCompleted:  stats.PiecesComplete,
		PieceLength:      pieceLength,
		FileCount:        fileCount,
		SelectedFiles:    selectedFiles,
		Sequential:       sequential,
		Private:          isPrivate,
		Trackers:         trackers,
	})
}

func (a *App) handlePauseAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	affected := 0
	a.mu.Lock()
	for _, t := range a.client.Torrents() {
		ih := t.InfoHash().HexString()
		if _, isStaged := a.staged[ih]; isStaged {
			continue
		}
		meta := a.saved[ih]
		if meta != nil && meta.Paused {
			continue
		}
		if t.Info() != nil && t.Length() > 0 && t.BytesCompleted() >= t.Length() {
			continue
		}
		t.DisallowDataDownload()
		t.DisallowDataUpload()
		if meta != nil {
			meta.Paused = true
		}
		affected++
	}
	a.mu.Unlock()
	a.saveState()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"affected": affected})
}

func (a *App) handleResumeAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	affected := 0
	a.mu.Lock()
	for _, t := range a.client.Torrents() {
		ih := t.InfoHash().HexString()
		if _, isStaged := a.staged[ih]; isStaged {
			continue
		}
		meta := a.saved[ih]
		if meta == nil || !meta.Paused {
			continue
		}
		t.AllowDataDownload()
		t.AllowDataUpload()
		meta.Paused = false
		exclCopy := append([]int(nil), meta.ExcludedFiles...)
		go func(tor *torrent.Torrent, excl []int) {
			<-tor.GotInfo()
			tor.DownloadAll()
			if len(excl) > 0 {
				applyFileSelection(tor, excl)
			}
		}(t, exclCopy)
		affected++
	}
	a.mu.Unlock()
	a.saveState()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"affected": affected})
}
