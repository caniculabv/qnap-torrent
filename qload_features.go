package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

type TorrentFileDTO struct {
	Index    int     `json:"index"`
	Path     string  `json:"path"`
	Size     int64   `json:"size"`
	Progress float64 `json:"progress"`
	Selected bool    `json:"selected"`
}

type RssRule struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	FeedURL        string `json:"feed_url"`
	Pattern        string `json:"pattern"`
	ExcludePattern string `json:"exclude_pattern"`
	Category       string `json:"category"`
	Enabled        bool   `json:"enabled"`
	Matches        int    `json:"matches"`
	LastRun        string `json:"last_run"`
}

type RssFeedItemDTO struct {
	Title       string `json:"title"`
	DownloadURL string `json:"download_url"`
	Category    string `json:"category"`
	PubDate     string `json:"pub_date"`
	FeedName    string `json:"feed_name"`
}

type rssStoreState struct {
	Rules []RssRule `json:"rules"`
	Seen  []string  `json:"seen"`
}

var (
	rssMu      sync.Mutex
	rssRules   []RssRule
	rssSeenMap = make(map[string]bool)
)

func getNasTelemetry(dataDir string) (int64, int) {
	var stat syscall.Statfs_t
	var freeBytes int64
	if err := syscall.Statfs(dataDir, &stat); err == nil {
		freeBytes = int64(stat.Bavail) * int64(stat.Bsize)
	}
	tempC := 0
	if raw, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		if val, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil {
			if val > 1000 {
				val /= 1000
			}
			tempC = val
		}
	}
	return freeBytes, tempC
}

func applyFileSelection(t *torrent.Torrent, excluded []int) {
	if t.Info() == nil {
		return
	}
	skip := make(map[int]bool, len(excluded))
	for _, idx := range excluded {
		skip[idx] = true
	}
	for i, f := range t.Files() {
		if skip[i] {
			f.SetPriority(torrent.PiecePriorityNone)
		} else {
			f.SetPriority(torrent.PiecePriorityNormal)
		}
	}
}

func (a *App) handleTorrentFiles(w http.ResponseWriter, r *http.Request, ih string) {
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

	if r.Method == http.MethodPost {
		if target.Info() == nil {
			http.Error(w, "Metadata still downloading", http.StatusAccepted)
			return
		}
		var payload struct {
			Excluded []int `json:"excluded"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		if meta := a.saved[ih]; meta != nil {
			meta.ExcludedFiles = payload.Excluded
		}
		applyFileSelection(target, payload.Excluded)
		a.mu.Unlock()
		a.saveState()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	a.mu.Lock()
	st, isStaged := a.staged[ih]
	if isStaged {
		st.LastTouched = time.Now()
	}
	skip := make(map[int]bool)
	if meta := a.saved[ih]; meta != nil {
		for _, idx := range meta.ExcludedFiles {
			skip[idx] = true
		}
	}
	stats := target.Stats()
	metaReady := target.Info() != nil
	var totalBytes int64
	if metaReady {
		totalBytes = target.Length()
	}
	name := target.Name()
	if name == "" {
		name = ih
	}
	out := buildTorrentFileDTOs(target, skip)
	a.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"info_hash":      ih,
		"name":           name,
		"staged":         isStaged,
		"metadata_ready": metaReady,
		"peers":          stats.ActivePeers + stats.PendingPeers,
		"active_peers":   stats.ActivePeers,
		"total_peers":    stats.TotalPeers,
		"total_bytes":    totalBytes,
		"files":          out,
	})
}

func (a *App) rssStatePath() string {
	return filepath.Join(a.cfg.DataDir, "rss_rules.json")
}

func (a *App) loadRssState() {
	rssMu.Lock()
	defer rssMu.Unlock()
	raw, err := os.ReadFile(a.rssStatePath())
	if err != nil {
		return
	}
	var st rssStoreState
	if json.Unmarshal(raw, &st) == nil {
		rssRules = st.Rules
		for _, k := range st.Seen {
			rssSeenMap[k] = true
		}
	}
}

func (a *App) saveRssState() {
	rssMu.Lock()
	seen := make([]string, 0, len(rssSeenMap))
	for k := range rssSeenMap {
		seen = append(seen, k)
	}
	if len(seen) > 1000 {
		seen = seen[len(seen)-1000:]
	}
	st := rssStoreState{Rules: rssRules, Seen: seen}
	data, _ := json.MarshalIndent(st, "", "  ")
	rssMu.Unlock()
	_ = os.WriteFile(a.rssStatePath(), data, 0644)
}

func (a *App) handleRss(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		rssMu.Lock()
		list := append([]RssRule(nil), rssRules...)
		rssMu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"rules": list})

	case http.MethodPost:
		if strings.HasSuffix(r.URL.Path, "/check") {
			go a.pollRssFeeds()
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "polling"})
			return
		}
		var rule RssRule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(rule.FeedURL) == "" {
			http.Error(w, "Feed URL is required", http.StatusBadRequest)
			return
		}
		if rule.Category == "" {
			rule.Category = "Filme"
		}
		rule.Pattern = strings.TrimSpace(rule.Pattern)
		rule.ExcludePattern = strings.TrimSpace(rule.ExcludePattern)
		if strings.TrimSpace(rule.Name) == "" {
			rule.Name = rule.Category + " Feed"
		}
		rule.ID = fmt.Sprintf("rss_%d", time.Now().UnixNano())
		rule.Enabled = true
		rssMu.Lock()
		rssRules = append(rssRules, rule)
		rssMu.Unlock()
		a.saveRssState()
		if rule.Pattern != "" {
			go a.pollRssFeeds()
		}
		_ = json.NewEncoder(w).Encode(rule)

	case http.MethodDelete:
		id := strings.TrimPrefix(r.URL.Path, "/api/rss/")
		rssMu.Lock()
		filtered := rssRules[:0]
		for _, item := range rssRules {
			if item.ID != id {
				filtered = append(filtered, item)
			}
		}
		rssRules = filtered
		rssMu.Unlock()
		a.saveRssState()
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
	}
}

type xmlRssFullDoc struct {
	Channel struct {
		Items []struct {
			Title     string `xml:"title"`
			Link      string `xml:"link"`
			PubDate   string `xml:"pubDate"`
			Enclosure struct {
				URL string `xml:"url,attr"`
			} `xml:"enclosure"`
		} `xml:"item"`
	} `xml:"channel"`
}

func (a *App) handleRssFeedBrowse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost {
		var req struct {
			DownloadURL string `json:"download_url"`
			Category    string `json:"category"`
			DestPath    string `json:"dest_path"`
			Excluded    []int  `json:"excluded"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.DownloadURL) == "" {
			http.Error(w, "Invalid download_url", http.StatusBadRequest)
			return
		}
		if req.Category == "" {
			req.Category = "General"
		}
		if _, _, err := a.resolveDestination(req.Category, req.DestPath); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		if !a.enqueueFromRssWithOpts(strings.TrimSpace(req.DownloadURL), req.Category, req.DestPath, req.Excluded) {
			http.Error(w, "Failed to enqueue torrent from RSS", http.StatusBadGateway)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	catFilter := strings.TrimSpace(r.URL.Query().Get("category"))
	rssMu.Lock()
	rulesCopy := append([]RssRule(nil), rssRules...)
	rssMu.Unlock()

	httpClient := &http.Client{Timeout: 20 * time.Second}
	var items []RssFeedItemDTO

	for _, rule := range rulesCopy {
		if strings.TrimSpace(rule.FeedURL) == "" {
			continue
		}
		if catFilter != "" && !strings.EqualFold(catFilter, "All") && !strings.EqualFold(rule.Category, catFilter) {
			continue
		}
		req, err := http.NewRequest(http.MethodGet, rule.FeedURL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Transmission/4.0.5")
		resp, err := httpClient.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()

		var doc xmlRssFullDoc
		if xml.Unmarshal(body, &doc) != nil {
			continue
		}
		for i, it := range doc.Channel.Items {
			if i >= 100 {
				break
			}
			dl := it.Enclosure.URL
			if dl == "" {
				dl = it.Link
			}
			if dl == "" {
				continue
			}
			items = append(items, RssFeedItemDTO{
				Title:       strings.TrimSpace(it.Title),
				DownloadURL: dl,
				Category:    rule.Category,
				PubDate:     strings.TrimSpace(it.PubDate),
				FeedName:    rule.Name,
			})
		}
	}

	_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
}

func (a *App) startRssWorker() {
	a.loadRssState()
	go func() {
		time.Sleep(15 * time.Second)
		a.pollRssFeeds()
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			a.pollRssFeeds()
		}
	}()
}

func (a *App) pollRssFeeds() {
	rssMu.Lock()
	rulesCopy := append([]RssRule(nil), rssRules...)
	rssMu.Unlock()
	if len(rulesCopy) == 0 {
		return
	}

	httpClient := &http.Client{Timeout: 20 * time.Second}
	updated := false

	for idx, rule := range rulesCopy {
		// Empty Pattern means browse-only category feed (Download Station subscription without auto-filter)
		if !rule.Enabled || strings.TrimSpace(rule.Pattern) == "" {
			continue
		}
		re, err := regexp.Compile("(?i)" + rule.Pattern)
		if err != nil {
			continue
		}
		var exclRe *regexp.Regexp
		if strings.TrimSpace(rule.ExcludePattern) != "" {
			exclRe, _ = regexp.Compile("(?i)" + rule.ExcludePattern)
		}

		req, err := http.NewRequest(http.MethodGet, rule.FeedURL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Transmission/4.0.5")
		resp, err := httpClient.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()

		var doc xmlRssFullDoc
		if err := xml.Unmarshal(body, &doc); err != nil {
			continue
		}

		nowStr := time.Now().Format("15:04")
		rssMu.Lock()
		if idx < len(rssRules) && rssRules[idx].ID == rule.ID {
			rssRules[idx].LastRun = nowStr
			updated = true
		}
		rssMu.Unlock()

		for _, item := range doc.Channel.Items {
			if !re.MatchString(item.Title) {
				continue
			}
			if exclRe != nil && exclRe.MatchString(item.Title) {
				continue
			}
			dlURL := item.Enclosure.URL
			if dlURL == "" {
				dlURL = item.Link
			}
			if dlURL == "" {
				continue
			}
			seenKey := rule.ID + "::" + item.Title
			rssMu.Lock()
			already := rssSeenMap[seenKey]
			if !already {
				rssSeenMap[seenKey] = true
			}
			rssMu.Unlock()
			if already {
				continue
			}

			if a.enqueueFromRss(dlURL, rule.Category) {
				log.Printf("[RSS] Matched '%s' -> %s", item.Title, rule.Category)
				rssMu.Lock()
				if idx < len(rssRules) && rssRules[idx].ID == rule.ID {
					rssRules[idx].Matches++
					updated = true
				}
				rssMu.Unlock()
			}
		}
	}

	if updated {
		a.saveRssState()
	}
}

func (a *App) enqueueFromRss(dlURL, category string) bool {
	return a.enqueueFromRssWithOpts(dlURL, category, "", nil)
}

func (a *App) enqueueFromRssWithOpts(dlURL, category, destPath string, excluded []int) bool {
	dest, resolvedCat, err := a.resolveDestination(category, destPath)
	if err != nil {
		return false
	}
	_ = os.MkdirAll(dest, 0775)

	var spec *torrent.TorrentSpec
	savedItem := &SavedTorrent{
		Category:      resolvedCat,
		DestPath:      dest,
		Paused:        false,
		ExcludedFiles: append([]int(nil), excluded...),
	}

	if strings.HasPrefix(dlURL, "magnet:") {
		mSpec, err := torrent.TorrentSpecFromMagnetUri(dlURL)
		if err != nil {
			return false
		}
		storageDir, stagePath, moved := a.prepareDownloadStorage(dest, mSpec.InfoHash.HexString(), nil)
		savedItem.StagingPath = stagePath
		savedItem.MovedToFinal = moved
		mSpec.Storage = storage.NewFile(storageDir)
		spec = mSpec
		savedItem.MagnetURI = dlURL
	} else {
		client := &http.Client{Timeout: 20 * time.Second}
		req, err := http.NewRequest(http.MethodGet, dlURL, nil)
		if err != nil {
			return false
		}
		req.Header.Set("User-Agent", "Transmission/4.0.5")
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()

		torrentsDir := filepath.Join(a.cfg.DataDir, "torrents")
		_ = os.MkdirAll(torrentsDir, 0755)
		savedPath := filepath.Join(torrentsDir, fmt.Sprintf("rss_%d.torrent", time.Now().UnixNano()))
		out, err := os.Create(savedPath)
		if err != nil {
			return false
		}
		_, _ = io.Copy(out, io.LimitReader(resp.Body, 16<<20))
		out.Close()

		mi, err := metainfo.LoadFromFile(savedPath)
		if err != nil {
			_ = os.Remove(savedPath)
			return false
		}
		var parsedInfo *metainfo.Info
		if info, err := mi.UnmarshalInfo(); err == nil {
			parsedInfo = &info
		}
		storageDir, stagePath, moved := a.prepareDownloadStorage(dest, mi.HashInfoBytes().HexString(), parsedInfo)
		savedItem.StagingPath = stagePath
		savedItem.MovedToFinal = moved
		spec = &torrent.TorrentSpec{
			InfoHash:  mi.HashInfoBytes(),
			InfoBytes: mi.InfoBytes,
			Trackers:  mi.UpvertedAnnounceList(),
			Storage:   storage.NewFile(storageDir),
		}
		savedItem.TorrentFile = savedPath
	}

	t, _, err := a.client.AddTorrentSpec(spec)
	if err != nil {
		return false
	}
	ih := t.InfoHash().HexString()
	savedItem.InfoHash = ih

	a.mu.Lock()
	a.saved[ih] = savedItem
	a.mu.Unlock()
	a.saveState()

	exclCopy := append([]int(nil), savedItem.ExcludedFiles...)
	go func() {
		<-t.GotInfo()
		t.DownloadAll()
		if len(exclCopy) > 0 {
			applyFileSelection(t, exclCopy)
		}
	}()
	return true
}
