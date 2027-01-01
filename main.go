package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"golang.org/x/time/rate"
)

//go:embed web/*
var webFS embed.FS

type Config struct {
	Port               int               `json:"port"`
	PeerPort           int               `json:"peer_port"`
	ApiToken           string            `json:"api_token"`
	DataDir            string            `json:"data_dir"`
	Categories         map[string]string `json:"categories"`
	TurtleEnabled      bool              `json:"turtle_enabled"`
	TurtleDownloadKBps int               `json:"turtle_download_kbps"`
	TurtleUploadKBps   int               `json:"turtle_upload_kbps"`
	TempStagingEnabled bool              `json:"temp_staging_enabled"`
	FileListUsername   string            `json:"filelist_username,omitempty"`
	FileListPasskey    string            `json:"filelist_passkey,omitempty"`
	JellyfinEnabled    bool              `json:"jellyfin_enabled,omitempty"`
	JellyfinURL        string            `json:"jellyfin_url,omitempty"`
	JellyfinAPIKey     string            `json:"jellyfin_api_key,omitempty"`
}

type SavedTorrent struct {
	InfoHash      string `json:"info_hash"`
	Category      string `json:"category"`
	DestPath      string `json:"dest_path,omitempty"`
	StagingPath   string `json:"staging_path,omitempty"`
	MovedToFinal  bool   `json:"moved_to_final,omitempty"`
	Sequential    bool   `json:"sequential,omitempty"`
	TorrentFile   string `json:"torrent_file"`
	MagnetURI     string `json:"magnet_uri"`
	Paused        bool   `json:"paused"`
	ExcludedFiles []int  `json:"excluded_files,omitempty"`
}

type TorrentDTO struct {
	InfoHash      string  `json:"info_hash"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	DestPath      string  `json:"dest_path,omitempty"`
	Status        string  `json:"status"`
	Progress      float64 `json:"progress"`
	TotalBytes    int64   `json:"total_bytes"`
	BytesDone     int64   `json:"bytes_done"`
	DownloadSpeed float64 `json:"download_speed"`
	UploadSpeed   float64 `json:"upload_speed"`
	EtaSeconds    int64   `json:"eta_seconds"`
	Peers         int     `json:"peers"`
	FileCount     int     `json:"file_count"`
	SelectedFiles int     `json:"selected_files"`
	Sequential    bool    `json:"sequential"`
}

type App struct {
	cfg        Config
	configPath string
	client     *torrent.Client
	dlLimiter  *rate.Limiter
	ulLimiter  *rate.Limiter
	mu         sync.RWMutex
	movingMu   sync.Mutex
	moving     map[string]bool
	saved      map[string]*SavedTorrent
	staged     map[string]*StagedTorrent
	prevBytes  map[string]struct {
		read, written int64
		at            time.Time
	}
}

func generateTransmission405PeerID() string {
	const chars = "0123456789abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return "-TR4050-" + string(b)
}

func generateAPIToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func isWritableDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	f, err := os.CreateTemp(path, ".st_write_check_*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func discoverCategories() map[string]string {
	candidates := []struct {
		name string
		path string
	}{
		{"Filme", "/share/Filme"},
		{"Seriale", "/share/Seriale"},
		{"Desene Animate", "/share/Desene Animate"},
		{"Public", "/share/Public"},
		{"Download", "/share/Download"},
	}
	cats := make(map[string]string)
	general := ""
	for _, c := range candidates {
		if info, err := os.Stat(c.path); err == nil && info.IsDir() {
			cats[c.name] = c.path
			if general == "" && isWritableDir(c.path) {
				general = c.path
			}
		}
	}
	if general == "" {
		if entries, err := os.ReadDir("/share"); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					p := filepath.Join("/share", e.Name())
					if isWritableDir(p) {
						general = p
						break
					}
				}
			}
		}
	}
	if general == "" {
		general = "/share/Download"
	}
	cats["General"] = general
	return cats
}

func loadOrCreateConfig(path string) Config {
	defaultCfg := Config{
		Port:     8095,
		PeerPort: 51413,
		ApiToken: "change-me-1234",
		DataDir:  filepath.Dir(path),
		Categories: map[string]string{
			"Movies":   "/share/Multimedia/Movies",
			"TV Shows": "/share/Multimedia/TV Shows",
			"General":  "/share/Download",
		},
		TurtleEnabled:      false,
		TurtleDownloadKBps: defaultTurtleDLKB,
		TurtleUploadKBps:   defaultTurtleULKB,
		TempStagingEnabled: true,
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			freshCfg := Config{
				Port:               8095,
				PeerPort:           51413,
				ApiToken:           generateAPIToken(),
				DataDir:            filepath.Dir(path),
				Categories:         discoverCategories(),
				TurtleEnabled:      false,
				TurtleDownloadKBps: 5120,
				TurtleUploadKBps:   1024,
				TempStagingEnabled: true,
			}
			_ = os.MkdirAll(filepath.Dir(path), 0755)
			b, _ := json.MarshalIndent(freshCfg, "", "  ")
			_ = os.WriteFile(path, b, 0600)
			return freshCfg
		}
		return defaultCfg
	}
	_ = json.Unmarshal(data, &defaultCfg)
	if defaultCfg.TurtleDownloadKBps < 0 {
		defaultCfg.TurtleDownloadKBps = defaultTurtleDLKB
	}
	if defaultCfg.TurtleUploadKBps < 0 {
		defaultCfg.TurtleUploadKBps = defaultTurtleULKB
	}
	return defaultCfg
}

func (a *App) saveState() {
	a.mu.RLock()
	b, _ := json.MarshalIndent(a.saved, "", "  ")
	dataDir := a.cfg.DataDir
	a.mu.RUnlock()

	statePath := filepath.Join(dataDir, "state.json")
	tmp, err := os.CreateTemp(dataDir, "state.*.json.tmp")
	if err != nil {
		_ = os.WriteFile(statePath, b, 0600)
		return
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return
	}
	_ = tmp.Chmod(0600)
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return
	}
	_ = os.Rename(tmpName, statePath)
}

func (a *App) loadState() {
	data, err := os.ReadFile(filepath.Join(a.cfg.DataDir, "state.json"))
	if err != nil {
		return
	}
	var items map[string]*SavedTorrent
	if err := json.Unmarshal(data, &items); err != nil {
		return
	}
	for _, item := range items {
		dest := strings.TrimSpace(item.DestPath)
		if dest == "" {
			dest = a.cfg.Categories[item.Category]
		}
		if dest == "" {
			dest = a.cfg.Categories["General"]
		}
		_ = os.MkdirAll(dest, 0775)
		storageDir := dest
		if !item.MovedToFinal && strings.TrimSpace(item.StagingPath) != "" {
			storageDir = item.StagingPath
			_ = os.MkdirAll(storageDir, 0755)
		}
		spec := &torrent.TorrentSpec{
			Storage: storage.NewFile(storageDir),
		}
		if item.TorrentFile != "" {
			mi, err := metainfo.LoadFromFile(item.TorrentFile)
			if err != nil {
				continue
			}
			spec.InfoHash = mi.HashInfoBytes()
			spec.InfoBytes = mi.InfoBytes
			spec.Trackers = mi.UpvertedAnnounceList()
		} else if item.MagnetURI != "" {
			mSpec, err := torrent.TorrentSpecFromMagnetUri(item.MagnetURI)
			if err != nil {
				continue
			}
			mSpec.Storage = storage.NewFile(storageDir)
			spec = mSpec
		}
		if item.Paused {
			spec.DisallowDataDownload = true
			spec.DisallowDataUpload = true
		}
		t, _, err := a.client.AddTorrentSpec(spec)
		if err != nil {
			continue
		}
		a.saved[t.InfoHash().HexString()] = item
		if !item.Paused {
			exclCopy := append([]int(nil), item.ExcludedFiles...)
			seq := item.Sequential
			go func(tor *torrent.Torrent, excl []int, sequential bool) {
				<-tor.GotInfo()
				tor.DownloadAll()
				if len(excl) > 0 {
					applyFileSelection(tor, excl)
				}
				if sequential {
					applySequentialPriorities(tor, true)
				}
			}(t, exclCopy, seq)
		} else if len(item.ExcludedFiles) > 0 {
			exclCopy := append([]int(nil), item.ExcludedFiles...)
			go func(tor *torrent.Torrent, excl []int) {
				<-tor.GotInfo()
				applyFileSelection(tor, excl)
			}(t, exclCopy)
		}
	}
}

func isPrivateIP(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xff == "" {
		return ip.IsLoopback() || ip.IsPrivate()
	}
	if !ip.IsLoopback() {
		return false
	}
	for _, part := range strings.Split(xff, ",") {
		fwdIP := net.ParseIP(strings.TrimSpace(part))
		if fwdIP == nil || (!fwdIP.IsLoopback() && !fwdIP.IsPrivate()) {
			return false
		}
	}
	return true
}

func (a *App) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Token")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		if !isPrivateIP(r) {
			token := strings.TrimSpace(r.Header.Get("X-API-Token"))
			if token == "" {
				token = strings.TrimSpace(r.URL.Query().Get("token"))
			}
			if !validAPIToken(token, a.cfg.ApiToken) {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	}
}

func (a *App) handleList(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	a.mu.Lock()

	var list []TorrentDTO
	var totalDown, totalUp float64

	if a.client != nil {
		for _, t := range a.client.Torrents() {
		ih := t.InfoHash().HexString()
		if _, isStaged := a.staged[ih]; isStaged {
			continue
		}
		meta := a.saved[ih]
		cat := "General"
		destPath := a.cfg.Categories["General"]
		paused := false
		sequential := false
		if meta != nil {
			cat = meta.Category
			paused = meta.Paused
			sequential = meta.Sequential
			if meta.DestPath != "" {
				destPath = meta.DestPath
			} else if d := a.cfg.Categories[cat]; d != "" {
				destPath = d
			}
		}

		var totalBytes, doneBytes int64
		fileCount, selectedFiles := 0, 0
		if t.Info() != nil {
			totalBytes = t.Length()
			doneBytes = t.BytesCompleted()
			fileCount = len(t.Files())
			excl := 0
			if meta != nil {
				excl = len(meta.ExcludedFiles)
			}
			selectedFiles = fileCount - excl
			if selectedFiles < 0 {
				selectedFiles = 0
			}
		}

		stats := t.Stats()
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
		a.prevBytes[ih] = struct {
			read, written int64
			at            time.Time
		}{curRead, curWritten, now}

		if dlSpeed < 0 {
			dlSpeed = 0
		}
		if ulSpeed < 0 {
			ulSpeed = 0
		}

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

		totalDown += dlSpeed
		totalUp += ulSpeed

		name := t.Name()
		if name == "" {
			name = ih
		}

		list = append(list, TorrentDTO{
			InfoHash:      ih,
			Name:          name,
			Category:      cat,
			DestPath:      destPath,
			Status:        status,
			Progress:      progress,
			TotalBytes:    totalBytes,
			BytesDone:     doneBytes,
			DownloadSpeed: dlSpeed,
			UploadSpeed:   ulSpeed,
			EtaSeconds:    eta,
			Peers:         stats.ActivePeers,
			FileCount:     fileCount,
			SelectedFiles: selectedFiles,
			Sequential:    sequential,
		})
	}
	}

	var cats []string
	for k := range a.cfg.Categories {
		cats = append(cats, k)
	}
	turtleEnabled := a.cfg.TurtleEnabled
	turtleDL := a.cfg.TurtleDownloadKBps
	turtleUL := a.cfg.TurtleUploadKBps
	tempStagingEnabled := a.cfg.TempStagingEnabled
	a.mu.Unlock()

	freeBytes, tempC := getNasTelemetry(a.cfg.DataDir)
	volumes := a.getStorageVolumes()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"torrents":             list,
		"total_download":       totalDown,
		"total_upload":         totalUp,
		"categories":           cats,
		"free_space_bytes":     freeBytes,
		"temp_c":               tempC,
		"volumes":              volumes,
		"turtle_enabled":       turtleEnabled,
		"turtle_download_kbps": turtleDL,
		"turtle_upload_kbps":   turtleUL,
		"temp_staging_enabled": tempStagingEnabled,
	})
}

func (a *App) handleAdd(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(32 << 20)
	category := r.FormValue("category")
	destPath := r.FormValue("dest_path")
	dest, resolvedCat, err := a.resolveDestination(category, destPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err := os.MkdirAll(dest, 0775); err != nil {
		http.Error(w, "Failed to prepare destination directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var excluded []int
	if exclRaw := strings.TrimSpace(r.FormValue("excluded")); exclRaw != "" {
		if err := json.Unmarshal([]byte(exclRaw), &excluded); err != nil {
			http.Error(w, "Invalid excluded file indices", http.StatusBadRequest)
			return
		}
	}

	seqRaw := strings.TrimSpace(r.FormValue("sequential"))
	sequential := strings.EqualFold(seqRaw, "true") || seqRaw == "1"

	var spec *torrent.TorrentSpec
	savedItem := &SavedTorrent{
		Category:      resolvedCat,
		DestPath:      dest,
		Paused:        false,
		Sequential:    sequential,
		ExcludedFiles: excluded,
	}

	file, header, err := r.FormFile("torrent")
	if err == nil {
		defer file.Close()
		torrentsDir := filepath.Join(a.cfg.DataDir, "torrents")
		_ = os.MkdirAll(torrentsDir, 0755)
		savedPath := filepath.Join(torrentsDir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(header.Filename)))
		out, err := os.Create(savedPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = io.Copy(out, file)
		out.Close()

		mi, err := metainfo.LoadFromFile(savedPath)
		if err != nil {
			http.Error(w, "Invalid .torrent file", http.StatusBadRequest)
			return
		}
		var parsedInfo *metainfo.Info
		if info, err := mi.UnmarshalInfo(); err == nil {
			parsedInfo = &info
		}
		ihHex := mi.HashInfoBytes().HexString()
		storageDir, stagePath, moved := a.prepareDownloadStorage(dest, ihHex, parsedInfo)
		savedItem.StagingPath = stagePath
		savedItem.MovedToFinal = moved

		spec = &torrent.TorrentSpec{
			InfoHash:  mi.HashInfoBytes(),
			InfoBytes: mi.InfoBytes,
			Trackers:  mi.UpvertedAnnounceList(),
			Storage:   storage.NewFile(storageDir),
		}
		savedItem.TorrentFile = savedPath
	} else {
		magnet := strings.TrimSpace(r.FormValue("magnet"))
		if magnet == "" {
			http.Error(w, "Provide a .torrent file or magnet link", http.StatusBadRequest)
			return
		}
		mSpec, err := torrent.TorrentSpecFromMagnetUri(magnet)
		if err != nil {
			http.Error(w, "Invalid magnet link", http.StatusBadRequest)
			return
		}
		ihHex := mSpec.InfoHash.HexString()
		storageDir, stagePath, moved := a.prepareDownloadStorage(dest, ihHex, nil)
		savedItem.StagingPath = stagePath
		savedItem.MovedToFinal = moved

		mSpec.Storage = storage.NewFile(storageDir)
		spec = mSpec
		savedItem.MagnetURI = magnet
	}

	t, _, err := a.client.AddTorrentSpec(spec)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	ih := t.InfoHash().HexString()
	savedItem.InfoHash = ih

	a.mu.Lock()
	a.saved[ih] = savedItem
	a.mu.Unlock()
	a.saveState()

	exclCopy := append([]int(nil), savedItem.ExcludedFiles...)
	seqEnabled := savedItem.Sequential
	go func() {
		<-t.GotInfo()
		t.DownloadAll()
		if len(exclCopy) > 0 {
			applyFileSelection(t, exclCopy)
		}
		if seqEnabled {
			applySequentialPriorities(t, true)
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "info_hash": ih, "dest_path": dest})
}

func (a *App) handleAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/torrents/"), "/")
	if len(parts) != 2 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	ih, action := parts[0], parts[1]
	switch action {
	case "details":
		a.handleTorrentDetails(w, r, ih)
		return
	case "files":
		a.handleTorrentFiles(w, r, ih)
		return
	case "commit":
		a.handleCommitStaged(w, r, ih)
		return
	case "stage":
		a.handleDeleteStaged(w, r, ih)
		return
	case "sequential":
		a.handleToggleSequential(w, r, ih)
		return
	}

	var target *torrent.Torrent
	if a.client != nil {
		for _, t := range a.client.Torrents() {
			if t.InfoHash().HexString() == ih {
				target = t
				break
			}
		}
	}
	if target == nil {
		http.Error(w, "Torrent not found", http.StatusNotFound)
		return
	}

	a.mu.Lock()
	meta := a.saved[ih]
	switch action {
	case "pause":
		target.DisallowDataDownload()
		target.DisallowDataUpload()
		if meta != nil {
			meta.Paused = true
		}
	case "resume":
		target.AllowDataDownload()
		target.AllowDataUpload()
		if meta != nil {
			meta.Paused = false
		}
		var exclCopy []int
		seqEnabled := false
		if meta != nil {
			if len(meta.ExcludedFiles) > 0 {
				exclCopy = append([]int(nil), meta.ExcludedFiles...)
			}
			seqEnabled = meta.Sequential
		}
		go func() {
			<-target.GotInfo()
			target.DownloadAll()
			if len(exclCopy) > 0 {
				applyFileSelection(target, exclCopy)
			}
			if seqEnabled {
				applySequentialPriorities(target, true)
			}
		}()
	case "delete":
		deleteFiles := r.URL.Query().Get("files") == "true"
		name := target.Name()
		cat := "General"
		stagingPath := ""
		if meta != nil {
			cat = meta.Category
			stagingPath = meta.StagingPath
			if meta.TorrentFile != "" {
				_ = os.Remove(meta.TorrentFile)
			}
		}
		target.Drop()
		delete(a.saved, ih)
		if deleteFiles {
			if stagingPath != "" {
				_ = os.RemoveAll(stagingPath)
			} else if name != "" {
				dest := ""
				if meta != nil && meta.DestPath != "" {
					dest = meta.DestPath
				} else {
					dest = a.cfg.Categories[cat]
				}
				if dest != "" && name != "." && name != ".." {
					targetPath := filepath.Join(dest, name)
					if targetPath != dest && isWithinRoot(dest, targetPath) {
						_ = os.RemoveAll(targetPath)
					}
				}
			}
		}
	}
	a.mu.Unlock()
	a.saveState()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	configPath := flag.String("config", "./config.json", "Path to config.json")
	flag.Parse()

	cfg := loadOrCreateConfig(*configPath)
	_ = os.MkdirAll(cfg.DataDir, 0755)

	dlLimiter := rate.NewLimiter(rate.Inf, minLimiterBurst)
	ulLimiter := rate.NewLimiter(rate.Inf, minLimiterBurst)

	clientCfg := torrent.NewDefaultClientConfig()
	clientCfg.DataDir = cfg.Categories["General"]
	clientCfg.ListenPort = cfg.PeerPort
	clientCfg.DownloadRateLimiter = dlLimiter
	clientCfg.UploadRateLimiter = ulLimiter
	// FileList Whitelist & Private Tracker Compliance
	clientCfg.PeerID = generateTransmission405PeerID()
	clientCfg.HTTPUserAgent = "Transmission/4.0.5"
	clientCfg.NoDHT = true
	clientCfg.DisablePEX = true
	clientCfg.NoDefaultPortForwarding = false

	client, err := torrent.NewClient(clientCfg)
	if err != nil {
		log.Fatalf("Failed to start BitTorrent engine: %v", err)
	}
	defer client.Close()

	app := &App{
		cfg:        cfg,
		configPath: *configPath,
		client:     client,
		dlLimiter:  dlLimiter,
		ulLimiter:  ulLimiter,
		saved:      make(map[string]*SavedTorrent),
		staged:     make(map[string]*StagedTorrent),
		moving:     make(map[string]bool),
		prevBytes:  make(map[string]struct{ read, written int64; at time.Time }),
	}
	app.applyTurtleLimits()
	app.loadState()
	app.startRssWorker()
	app.startStagedReaper()
	app.startStagingAndSeqWorker()

	sub, _ := fs.Sub(webFS, "web")
	_ = sub
	handler := app.buildHandler()

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("QNAP Torrent (Transmission/4.0.5 emulation) listening on %s", addr)
	log.Fatal(startDualServers(addr, ":8094", handler, cfg.ApiToken))
}

func (a *App) buildHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", webUIHandler)
	mux.Handle("/assets/cat/", catIconsHandler())
	mux.HandleFunc("/api/ping", a.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","client":"Transmission/4.0.5"}`))
	}))
	mux.HandleFunc("/api/fs/roots", a.authMiddleware(a.handleFsRoots))
	mux.HandleFunc("/api/fs/list", a.authMiddleware(a.handleFsList))
	mux.HandleFunc("/api/fs/mkdir", a.authMiddleware(a.handleFsMkdir))
	mux.HandleFunc("/api/settings/limits", a.authMiddleware(a.handleSettingsLimits))
	mux.HandleFunc("/api/settings/staging", a.authMiddleware(a.handleSettingsStaging))
	mux.HandleFunc("/api/settings/filelist", a.authMiddleware(a.handleSettingsFileList))
	mux.HandleFunc("/api/settings/filelist/", a.authMiddleware(a.handleSettingsFileList))
	mux.HandleFunc("/api/settings/jellyfin", a.authMiddleware(a.handleSettingsJellyfin))
	mux.HandleFunc("/api/settings/jellyfin/", a.authMiddleware(a.handleSettingsJellyfin))
	mux.HandleFunc("/api/settings/jellyfin/test", a.authMiddleware(a.handleSettingsJellyfinTest))
	mux.HandleFunc("/api/settings/jellyfin/test/", a.authMiddleware(a.handleSettingsJellyfinTest))
	mux.HandleFunc("/api/filelist/browse", a.authMiddleware(a.handleFileListBrowse))
	mux.HandleFunc("/api/filelist/browse/", a.authMiddleware(a.handleFileListBrowse))
	mux.HandleFunc("/api/filelist/latest", a.authMiddleware(a.handleFileListLatest))
	mux.HandleFunc("/api/filelist/search", a.authMiddleware(a.handleFileListSearch))
	mux.HandleFunc("/api/filelist/details", a.authMiddleware(a.handleFileListDetails))
	mux.HandleFunc("/api/filelist/load", a.authMiddleware(a.handleFileListLoad))
	mux.HandleFunc("/api/filelist/load/", a.authMiddleware(a.handleFileListLoad))
	mux.HandleFunc("/api/system/volumes", a.authMiddleware(a.handleSystemVolumes))
	mux.HandleFunc("/api/torrents", a.authMiddleware(a.handleList))
	mux.HandleFunc("/api/torrents/pause-all", a.authMiddleware(a.handlePauseAll))
	mux.HandleFunc("/api/torrents/resume-all", a.authMiddleware(a.handleResumeAll))
	mux.HandleFunc("/api/torrents/inspect", a.authMiddleware(a.handleInspect))
	mux.HandleFunc("/api/torrents/stage", a.authMiddleware(a.handleStageMagnet))
	mux.HandleFunc("/api/torrents/add", a.authMiddleware(a.handleAdd))
	mux.HandleFunc("/api/torrents/", a.authMiddleware(a.handleAction))
	mux.HandleFunc("/api/rss", a.authMiddleware(a.handleRss))
	mux.HandleFunc("/api/rss/feed", a.authMiddleware(a.handleRssFeedBrowse))
	mux.HandleFunc("/api/rss/", a.authMiddleware(a.handleRss))
	mux.HandleFunc("/api/tpb/search", a.authMiddleware(a.handleTpbSearch))
	return withSimpleTorrentPrefix(mux)
}

func collapseSlashes(p string) string {
	if p == "" {
		return "/"
	}
	if !strings.Contains(p, "//") {
		if !strings.HasPrefix(p, "/") {
			return "/" + p
		}
		return p
	}
	var b strings.Builder
	b.Grow(len(p))
	prevSlash := false
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '/' {
			if prevSlash {
				continue
			}
			prevSlash = true
		} else {
			prevSlash = false
		}
		b.WriteByte(c)
	}
	out := b.String()
	if !strings.HasPrefix(out, "/") {
		return "/" + out
	}
	return out
}

func withSimpleTorrentPrefix(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := collapseSlashes(r.URL.Path)
		if cleanPath == "/SimpleTorrent" {
			http.Redirect(w, r, "/SimpleTorrent/", http.StatusFound)
			return
		}
		cleanRawPath := ""
		if r.URL.RawPath != "" {
			cleanRawPath = collapseSlashes(r.URL.RawPath)
		}
		if strings.HasPrefix(cleanPath, "/SimpleTorrent/") {
			cleanPath = collapseSlashes(strings.TrimPrefix(cleanPath, "/SimpleTorrent"))
			if cleanRawPath != "" {
				cleanRawPath = collapseSlashes(strings.TrimPrefix(cleanRawPath, "/SimpleTorrent"))
			}
		}
		if cleanPath != r.URL.Path || cleanRawPath != r.URL.RawPath {
			r2 := r.Clone(r.Context())
			r2.URL.Path = cleanPath
			r2.URL.RawPath = cleanRawPath
			next.ServeHTTP(w, r2)
			return
		}
		next.ServeHTTP(w, r)
	})
}
