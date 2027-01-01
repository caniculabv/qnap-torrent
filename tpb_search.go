package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type tpbRawItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	InfoHash string `json:"info_hash"`
	Leechers string `json:"leechers"`
	Seeders  string `json:"seeders"`
	NumFiles string `json:"num_files"`
	Size     string `json:"size"`
	Username string `json:"username"`
	Added    string `json:"added"`
	Status   string `json:"status"`
	Category string `json:"category"`
}

type TpbSearchResult struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	InfoHash string `json:"info_hash"`
	Size     int64  `json:"size"`
	Seeders  int    `json:"seeders"`
	Leechers int    `json:"leechers"`
	Category string `json:"category"`
	Uploader string `json:"uploader"`
	Added    int64  `json:"added"`
	Magnet   string `json:"magnet"`
}

var tpbTrackers = []string{
	"udp://tracker.opentrackr.org:1337/announce",
	"udp://open.stealth.si:80/announce",
	"udp://tracker.torrent.eu.org:451/announce",
	"udp://tracker.bittor.pw:1337/announce",
	"udp://public.popcorn-tracker.org:6969/announce",
	"udp://tracker.dler.org:6969/announce",
	"udp://exodus.desync.com:6969",
	"udp://open.demonii.com:1337/announce",
}

func buildTpbMagnet(infoHash, name string) string {
	var b strings.Builder
	b.WriteString("magnet:?xt=urn:btih:")
	b.WriteString(strings.ToLower(strings.TrimSpace(infoHash)))
	b.WriteString("&dn=")
	b.WriteString(url.QueryEscape(name))
	for _, tr := range tpbTrackers {
		b.WriteString("&tr=")
		b.WriteString(url.QueryEscape(tr))
	}
	return b.String()
}

func mapTpbCategoryLabel(code string) string {
	switch {
	case strings.HasPrefix(code, "1"):
		return "Audio"
	case code == "205" || code == "208":
		return "TV Shows"
	case strings.HasPrefix(code, "2"):
		return "Movies / Video"
	case strings.HasPrefix(code, "3"):
		return "Applications"
	case strings.HasPrefix(code, "4"):
		return "Games"
	default:
		return "Other"
	}
}

func (a *App) handleTpbSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := strings.TrimSpace(r.URL.Query().Get("cat"))
	if q == "" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[]}`))
		return
	}

	endpoints := []string{
		fmt.Sprintf("https://apibay.org/q.php?q=%s&cat=%s", url.QueryEscape(q), url.QueryEscape(cat)),
		fmt.Sprintf("https://piratebay.party/api/q.php?q=%s&cat=%s", url.QueryEscape(q), url.QueryEscape(cat)),
	}

	client := &http.Client{Timeout: 12 * time.Second}
	var raw []tpbRawItem
	var lastErr error

	for _, ep := range endpoints {
		req, err := http.NewRequest(http.MethodGet, ep, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; SimpleTorrent/1.0)")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("upstream status %d", resp.StatusCode)
			continue
		}
		if err := json.Unmarshal(body, &raw); err == nil {
			lastErr = nil
			break
		} else {
			lastErr = err
		}
	}

	if lastErr != nil && len(raw) == 0 {
		http.Error(w, "TPB search failed: "+lastErr.Error(), http.StatusBadGateway)
		return
	}

	results := make([]TpbSearchResult, 0, len(raw))
	for _, item := range raw {
		if item.ID == "0" || item.InfoHash == "" || strings.HasPrefix(item.InfoHash, "00000000") {
			continue
		}
		sz, _ := strconv.ParseInt(item.Size, 10, 64)
		sd, _ := strconv.Atoi(item.Seeders)
		lc, _ := strconv.Atoi(item.Leechers)
		ad, _ := strconv.ParseInt(item.Added, 10, 64)
		results = append(results, TpbSearchResult{
			ID:       item.ID,
			Name:     item.Name,
			InfoHash: strings.ToLower(item.InfoHash),
			Size:     sz,
			Seeders:  sd,
			Leechers: lc,
			Category: mapTpbCategoryLabel(item.Category),
			Uploader: item.Username,
			Added:    ad,
			Magnet:   buildTpbMagnet(item.InfoHash, item.Name),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
}
