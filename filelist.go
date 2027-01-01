package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

const (
	fileListCacheTTL     = 60 * time.Second
	fileListCacheMaxSize = 30
	fileListHTTPTimeout  = 15 * time.Second
	fileListMaxTorrentSz = 10 << 20
	fileListMaxAPISz     = 4 << 20
)

var (
	fileListAPIBaseURL      = "https://filelist.io/api.php"
	fileListDownloadBaseURL = "https://filelist.io/download.php"
	fileListHTTPClient      = &http.Client{Timeout: fileListHTTPTimeout}
	fileListIMDBRegex       = regexp.MustCompile(`^tt\d+$`)
	fileListDigitsRegex     = regexp.MustCompile(`^\d+$`)
)

type fileListCacheEntry struct {
	items     []FileListItem
	expiresAt time.Time
}

type fileListCacheStore struct {
	mu      sync.Mutex
	entries map[string]fileListCacheEntry
}

var fileListBrowseCache = &fileListCacheStore{
	entries: make(map[string]fileListCacheEntry),
}

func (c *fileListCacheStore) get(key string) ([]FileListItem, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		return nil, false
	}
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		return nil, false
	}
	out := make([]FileListItem, len(entry.items))
	copy(out, entry.items)
	return out, true
}

func (c *fileListCacheStore) set(key string, items []FileListItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]fileListCacheEntry)
	}
	now := time.Now()
	for k, v := range c.entries {
		if now.After(v.expiresAt) {
			delete(c.entries, k)
		}
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= fileListCacheMaxSize {
		var oldestKey string
		var oldestTime time.Time
		first := true
		for k, v := range c.entries {
			if first || v.expiresAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.expiresAt
				first = false
			}
		}
		if oldestKey != "" {
			delete(c.entries, oldestKey)
		}
	}
	cp := make([]FileListItem, len(items))
	copy(cp, items)
	c.entries[key] = fileListCacheEntry{
		items:     cp,
		expiresAt: now.Add(fileListCacheTTL),
	}
}

func (c *fileListCacheStore) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[string]fileListCacheEntry)
}

type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		str = strings.TrimSpace(str)
		if str == "" {
			*f = 0
			return nil
		}
		if n, err := strconv.ParseInt(str, 10, 64); err == nil {
			*f = flexInt64(n)
			return nil
		}
		fv, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return err
		}
		*f = flexInt64(fv)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		if iv, err := n.Int64(); err == nil {
			*f = flexInt64(iv)
			return nil
		}
		if fv, err := n.Float64(); err == nil {
			*f = flexInt64(fv)
			return nil
		}
	}
	return fmt.Errorf("cannot parse %q as int64", s)
}

type flexInt int

func (f *flexInt) UnmarshalJSON(data []byte) error {
	var v flexInt64
	if err := v.UnmarshalJSON(data); err != nil {
		return err
	}
	*f = flexInt(v)
	return nil
}

type flexBool bool

func (f *flexBool) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = false
		return nil
	}
	switch strings.ToLower(s) {
	case "true":
		*f = true
		return nil
	case "false":
		*f = false
		return nil
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		switch strings.ToLower(strings.TrimSpace(str)) {
		case "", "0", "false", "no":
			*f = false
			return nil
		case "1", "true", "yes":
			*f = true
			return nil
		default:
			if n, err := strconv.ParseFloat(str, 64); err == nil {
				*f = flexBool(n != 0)
				return nil
			}
			return fmt.Errorf("cannot parse %q as bool", str)
		}
	}
	var n float64
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	*f = flexBool(n != 0)
	return nil
}

type flexString string

func (f *flexString) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*f = ""
		return nil
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		*f = flexString(str)
		return nil
	}
	*f = flexString(s)
	return nil
}

type rawFileListItem struct {
	ID               flexInt64  `json:"id"`
	Name             flexString `json:"name"`
	Category         flexString `json:"category"`
	Size             flexInt64  `json:"size"`
	Seeders          flexInt    `json:"seeders"`
	Leechers         flexInt    `json:"leechers"`
	TimesCompleted   flexInt    `json:"times_completed"`
	Files            flexInt    `json:"files"`
	Comments         flexInt    `json:"comments"`
	Freeleech        flexBool   `json:"freeleech"`
	DoubleUp         flexBool   `json:"doubleup"`
	Internal         flexBool   `json:"internal"`
	IMDb             flexString `json:"imdb"`
	UploadDate       flexString `json:"upload_date"`
	SmallDescription flexString `json:"small_description"`
}

type FileListItem struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Category         string `json:"category"`
	SizeBytes        int64  `json:"size_bytes"`
	Seeders          int    `json:"seeders"`
	Leechers         int    `json:"leechers"`
	TimesCompleted   int    `json:"times_completed"`
	Files            int    `json:"files"`
	Comments         int    `json:"comments"`
	Freeleech        bool   `json:"freeleech"`
	DoubleUp         bool   `json:"doubleup"`
	Internal         bool   `json:"internal"`
	IMDb             string `json:"imdb"`
	UploadDate       string `json:"upload_date"`
	SmallDescription string `json:"small_description"`
}

func parseFileListItems(body []byte) ([]FileListItem, error) {
	var raw []rawFileListItem
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	items := make([]FileListItem, 0, len(raw))
	for _, r := range raw {
		items = append(items, FileListItem{
			ID:               int64(r.ID),
			Name:             string(r.Name),
			Category:         string(r.Category),
			SizeBytes:        int64(r.Size),
			Seeders:          int(r.Seeders),
			Leechers:         int(r.Leechers),
			TimesCompleted:   int(r.TimesCompleted),
			Files:            int(r.Files),
			Comments:         int(r.Comments),
			Freeleech:        bool(r.Freeleech),
			DoubleUp:         bool(r.DoubleUp),
			Internal:         bool(r.Internal),
			IMDb:             string(r.IMDb),
			UploadDate:       string(r.UploadDate),
			SmallDescription: string(r.SmallDescription),
		})
	}
	return items, nil
}

func redactPasskey(msg, passkey string) string {
	if msg == "" || passkey == "" {
		return msg
	}
	out := strings.ReplaceAll(msg, passkey, "[REDACTED]")
	if escaped := url.QueryEscape(passkey); escaped != passkey {
		out = strings.ReplaceAll(out, escaped, "[REDACTED]")
	}
	return out
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func mapFileListErrorStatus(upstreamStatus int, errMsg string) int {
	switch upstreamStatus {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests:
		return upstreamStatus
	}
	lower := strings.ToLower(errMsg)
	if strings.Contains(lower, "rate") || strings.Contains(lower, "limit") || strings.Contains(lower, "too many") {
		return http.StatusTooManyRequests
	}
	if strings.Contains(lower, "unauthorized") || strings.Contains(lower, "invalid passkey") || strings.Contains(lower, "invalid username") || strings.Contains(lower, "credentials") {
		return http.StatusUnauthorized
	}
	if strings.Contains(lower, "forbidden") || strings.Contains(lower, "banned") || strings.Contains(lower, "disabled") {
		return http.StatusForbidden
	}
	return http.StatusBadGateway
}

func parseUpstreamErrorMessage(body []byte, passkey string) (string, bool) {
	var errObj struct {
		Error flexString `json:"error"`
	}
	if err := json.Unmarshal(body, &errObj); err == nil {
		msg := strings.TrimSpace(redactPasskey(string(errObj.Error), passkey))
		if msg != "" {
			return msg, true
		}
	}
	return "", false
}

func (a *App) sanitizedFileListSettings() map[string]interface{} {
	a.mu.RLock()
	username := a.cfg.FileListUsername
	hasPasskey := a.cfg.FileListPasskey != ""
	a.mu.RUnlock()
	return map[string]interface{}{
		"username":    username,
		"has_passkey": hasPasskey,
		"configured":  username != "" && hasPasskey,
	}
}

func (a *App) fileListCreds() (string, string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg.FileListUsername, a.cfg.FileListPasskey
}

func (a *App) handleSettingsFileList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		_ = json.NewEncoder(w).Encode(a.sanitizedFileListSettings())

	case http.MethodPost:
		var req struct {
			Username string `json:"username"`
			Passkey  string `json:"passkey"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		username := strings.TrimSpace(req.Username)
		passkey := strings.TrimSpace(req.Passkey)

		a.mu.Lock()
		if username == "" {
			a.cfg.FileListUsername = ""
			a.cfg.FileListPasskey = ""
		} else {
			a.cfg.FileListUsername = username
			if passkey != "" {
				a.cfg.FileListPasskey = passkey
			}
		}
		a.mu.Unlock()

		if err := a.saveConfig(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to save config")
			return
		}
		fileListBrowseCache.clear()
		_ = json.NewEncoder(w).Encode(a.sanitizedFileListSettings())

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

var fileListCategoryIDs = map[string]int{
	"movies sd":        1,
	"filme sd":         1,
	"movies dvd":       2,
	"filme dvd":        2,
	"movies dvd-ro":    3,
	"filme dvd-ro":     3,
	"movies hd":        4,
	"filme hd":         4,
	"flac":             5,
	"movies 4k":        6,
	"filme 4k":         6,
	"xxx":              7,
	"apps":             8,
	"software":         8,
	"programe":         8,
	"games pc":         9,
	"jocuri pc":        9,
	"games console":    10,
	"jocuri console":   10,
	"audio":            11,
	"music":            11,
	"audio/music":      11,
	"muzica":           11,
	"videoclips":       12,
	"videoclipuri":     12,
	"sport":            13,
	"tv-series sd":     14,
	"tv series sd":     14,
	"seriale sd":       14,
	"cartoons":         15,
	"animation":        15,
	"desene":           15,
	"desene animate":   15,
	"docs":             16,
	"documentaries":    16,
	"documentare":      16,
	"linux":            17,
	"various":          18,
	"diverse":          18,
	"movies hd-ro":     19,
	"filme hd-ro":      19,
	"movies blu-ray":   20,
	"filme blu-ray":    20,
	"movies 4k-ro":     20,
	"filme 4k-ro":      20,
	"tv-series hd":     21,
	"tv series hd":     21,
	"seriale hd":       21,
	"mobile":           22,
	"anime":            24,
	"movies 3d":        25,
	"filme 3d":         25,
	"movies 4k blu-ray": 26,
	"filme 4k blu-ray": 26,
	"tv-series 4k":     27,
	"tv series 4k":     27,
	"seriale 4k":       27,
	"ro dubbed":        28,
	"rodubbed":         28,
	"audio ro":         28,
	"dublat":           28,
}

func resolveFileListCategoryParam(raw string) (apiID string, exactName string) {
	cat := strings.TrimSpace(raw)
	if cat == "" {
		return "", ""
	}
	if fileListDigitsRegex.MatchString(cat) {
		return cat, ""
	}
	norm := strings.ToLower(strings.Join(strings.Fields(cat), " "))
	if id, ok := fileListCategoryIDs[norm]; ok {
		return strconv.Itoa(id), cat
	}
	return "", cat
}

func filterItemsByExactCategory(items []FileListItem, exactName string) []FileListItem {
	target := strings.ToLower(strings.TrimSpace(exactName))
	if target == "" {
		return items
	}
	out := make([]FileListItem, 0, len(items))
	for _, it := range items {
		if strings.ToLower(strings.TrimSpace(it.Category)) == target {
			out = append(out, it)
		}
	}
	return out
}

func buildFileListBrowseParams(q url.Values, username, passkey string) (url.Values, string, error) {
	mode := strings.ToLower(strings.TrimSpace(q.Get("mode")))
	if mode == "" {
		mode = "latest"
	}
	if mode != "latest" && mode != "search" {
		return nil, "", fmt.Errorf("invalid mode")
	}

	limit := 50
	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		if n, err := strconv.Atoi(rawLimit); err == nil && n > 0 {
			if n > 100 {
				n = 100
			}
			limit = n
		}
	}

	categoryID, _ := resolveFileListCategoryParam(q.Get("category"))

	freeleech := ""
	if strings.TrimSpace(q.Get("freeleech")) == "1" {
		freeleech = "1"
	}

	params := url.Values{}
	params.Set("username", username)
	params.Set("passkey", passkey)
	params.Set("limit", strconv.Itoa(limit))

	cacheParts := url.Values{}
	cacheParts.Set("mode", mode)
	cacheParts.Set("limit", strconv.Itoa(limit))

	if mode == "search" {
		searchQuery := strings.TrimSpace(q.Get("q"))
		if searchQuery == "" {
			searchQuery = strings.TrimSpace(q.Get("query"))
		}
		if searchQuery == "" {
			return nil, "", fmt.Errorf("search query is required")
		}
		searchType := "name"
		if fileListIMDBRegex.MatchString(searchQuery) {
			searchType = "imdb"
		}
		params.Set("action", "search-torrents")
		params.Set("type", searchType)
		params.Set("query", searchQuery)
		cacheParts.Set("type", searchType)
		cacheParts.Set("q", searchQuery)
	} else {
		params.Set("action", "latest-torrents")
	}

	if categoryID != "" {
		params.Set("category", categoryID)
		cacheParts.Set("category", categoryID)
	}
	if freeleech == "1" {
		params.Set("freeleech", "1")
		cacheParts.Set("freeleech", "1")
	}

	cacheParts.Set("u", username)
	return params, cacheParts.Encode(), nil
}

func (a *App) handleFileListLatest(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	q.Set("mode", "latest")
	r2 := r.Clone(r.Context())
	u := *r.URL
	u.RawQuery = q.Encode()
	r2.URL = &u
	a.handleFileListBrowse(w, r2)
}

func (a *App) handleFileListSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	q.Set("mode", "search")
	r2 := r.Clone(r.Context())
	u := *r.URL
	u.RawQuery = q.Encode()
	r2.URL = &u
	a.handleFileListBrowse(w, r2)
}

func (a *App) handleFileListBrowse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	username, passkey := a.fileListCreds()
	if username == "" || passkey == "" {
		writeJSONError(w, http.StatusBadRequest, "FileList credentials not configured")
		return
	}

	_, exactCatName := resolveFileListCategoryParam(r.URL.Query().Get("category"))
	params, cacheKey, err := buildFileListBrowseParams(r.URL.Query(), username, passkey)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if cached, ok := fileListBrowseCache.get(cacheKey); ok {
		if exactCatName != "" {
			cached = filterItemsByExactCategory(cached, exactCatName)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cached)
		return
	}

	targetURL := fileListAPIBaseURL + "?" + params.Encode()
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to build FileList request")
		return
	}
	req.Header.Set("User-Agent", "SimpleTorrent/2.1")

	resp, err := fileListHTTPClient.Do(req)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Failed to reach FileList API")
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, fileListMaxAPISz+1))
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Failed to read FileList API response")
		return
	}
	if len(body) > fileListMaxAPISz {
		writeJSONError(w, http.StatusBadGateway, "FileList API response too large")
		return
	}

	if errMsg, hasErr := parseUpstreamErrorMessage(body, passkey); hasErr {
		writeJSONError(w, mapFileListErrorStatus(resp.StatusCode, errMsg), errMsg)
		return
	}

	if resp.StatusCode != http.StatusOK {
		status := mapFileListErrorStatus(resp.StatusCode, "")
		msg := fmt.Sprintf("FileList API returned HTTP %d", resp.StatusCode)
		if resp.StatusCode == http.StatusTooManyRequests {
			msg = "FileList API rate limit reached"
		}
		writeJSONError(w, status, msg)
		return
	}

	items, err := parseFileListItems(body)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Invalid response from FileList API")
		return
	}

	fileListBrowseCache.set(cacheKey, items)
	if exactCatName != "" {
		items = filterItemsByExactCategory(items, exactCatName)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

func (a *App) handleFileListLoad(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ID         int64  `json:"id"`
		Category   string `json:"category"`
		DestPath   string `json:"dest_path"`
		Sequential bool   `json:"sequential"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if req.ID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "Invalid torrent ID")
		return
	}

	username, passkey := a.fileListCreds()
	if username == "" || passkey == "" {
		writeJSONError(w, http.StatusBadRequest, "FileList credentials not configured")
		return
	}

	dest, resolvedCat, err := a.resolveDestination(req.Category, req.DestPath)
	if err != nil {
		writeJSONError(w, http.StatusForbidden, err.Error())
		return
	}
	if err := os.MkdirAll(dest, 0775); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to prepare destination directory")
		return
	}

	dlURL := fmt.Sprintf("%s?id=%d&passkey=%s", fileListDownloadBaseURL, req.ID, url.QueryEscape(passkey))
	httpReq, err := http.NewRequestWithContext(r.Context(), http.MethodGet, dlURL, nil)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to build download request")
		return
	}
	httpReq.Header.Set("User-Agent", "SimpleTorrent/2.1")

	resp, err := fileListHTTPClient.Do(httpReq)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Failed to download torrent from FileList")
		return
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, fileListMaxTorrentSz+1))
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Failed to read torrent from FileList")
		return
	}
	if len(data) > fileListMaxTorrentSz {
		writeJSONError(w, http.StatusBadGateway, "Torrent file exceeds maximum allowed size")
		return
	}

	if resp.StatusCode != http.StatusOK {
		if errMsg, hasErr := parseUpstreamErrorMessage(data, passkey); hasErr {
			writeJSONError(w, mapFileListErrorStatus(resp.StatusCode, errMsg), errMsg)
			return
		}
		status := mapFileListErrorStatus(resp.StatusCode, "")
		msg := fmt.Sprintf("FileList download failed with HTTP %d", resp.StatusCode)
		if resp.StatusCode == http.StatusTooManyRequests {
			msg = "FileList rate limit reached"
		}
		writeJSONError(w, status, msg)
		return
	}

	mi, err := metainfo.Load(bytes.NewReader(data))
	if err != nil || len(mi.InfoBytes) == 0 {
		writeJSONError(w, http.StatusBadGateway, "Invalid torrent metainfo returned by FileList")
		return
	}
	parsedInfo, err := mi.UnmarshalInfo()
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Invalid torrent info returned by FileList")
		return
	}

	torrentsDir := filepath.Join(a.cfg.DataDir, "torrents")
	if err := os.MkdirAll(torrentsDir, 0755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to prepare torrents directory")
		return
	}
	savedPath := filepath.Join(torrentsDir, fmt.Sprintf("%d_filelist_%d.torrent", time.Now().UnixNano(), req.ID))
	if err := os.WriteFile(savedPath, data, 0600); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to save torrent file")
		return
	}

	ihHex := mi.HashInfoBytes().HexString()
	storageDir, stagePath, moved := a.prepareDownloadStorage(dest, ihHex, &parsedInfo)
	savedItem := &SavedTorrent{
		Category:     resolvedCat,
		DestPath:     dest,
		StagingPath:  stagePath,
		MovedToFinal: moved,
		Sequential:   req.Sequential,
		TorrentFile:  savedPath,
		Paused:       false,
	}

	spec := &torrent.TorrentSpec{
		InfoHash:  mi.HashInfoBytes(),
		InfoBytes: mi.InfoBytes,
		Trackers:  mi.UpvertedAnnounceList(),
		Storage:   storage.NewFile(storageDir),
	}

	t, _, err := a.client.AddTorrentSpec(spec)
	if err != nil {
		_ = os.Remove(savedPath)
		writeJSONError(w, http.StatusInternalServerError, redactPasskey(err.Error(), passkey))
		return
	}

	ih := t.InfoHash().HexString()
	savedItem.InfoHash = ih

	a.mu.Lock()
	a.saved[ih] = savedItem
	a.mu.Unlock()
	a.saveState()

	seqEnabled := savedItem.Sequential
	go func() {
		<-t.GotInfo()
		t.DownloadAll()
		if seqEnabled {
			applySequentialPriorities(t, true)
		}
	}()

	name := parsedInfo.BestName()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":    "ok",
		"info_hash": ih,
		"name":      name,
		"category":  resolvedCat,
		"dest_path": dest,
	})
}
