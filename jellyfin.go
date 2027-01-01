package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const jellyfinRequestTimeout = 8 * time.Second

var (
	jellyfinRefreshMu       sync.Mutex
	jellyfinLastRefresh     time.Time
	jellyfinRefreshDebounce = 15 * time.Second
	jellyfinHTTPClient      = &http.Client{Timeout: jellyfinRequestTimeout}
)

type jellyfinSettingsResponse struct {
	Enabled    bool   `json:"enabled"`
	URL        string `json:"url"`
	HasAPIKey  bool   `json:"has_api_key"`
	Configured bool   `json:"configured"`
}

func sanitizeJellyfinError(msg, apiKey string) string {
	msg = strings.TrimSpace(msg)
	if apiKey != "" {
		msg = strings.ReplaceAll(msg, apiKey, "[redacted]")
	}
	return msg
}

func normalizeJellyfinURL(raw string) string {
	return strings.TrimRight(strings.TrimSpace(raw), "/")
}

func setJellyfinAuthHeaders(req *http.Request, apiKey string) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return
	}
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=\"%s\"", key))
	req.Header.Set("X-Emby-Token", key)
}

func (a *App) sanitizedJellyfinSettings() jellyfinSettingsResponse {
	a.mu.RLock()
	enabled := a.cfg.JellyfinEnabled
	rawURL := normalizeJellyfinURL(a.cfg.JellyfinURL)
	hasKey := strings.TrimSpace(a.cfg.JellyfinAPIKey) != ""
	a.mu.RUnlock()

	return jellyfinSettingsResponse{
		Enabled:    enabled,
		URL:        rawURL,
		HasAPIKey:  hasKey,
		Configured: rawURL != "" && hasKey,
	}
}

func (a *App) handleSettingsJellyfin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		_ = json.NewEncoder(w).Encode(a.sanitizedJellyfinSettings())

	case http.MethodPost:
		var req struct {
			Enabled bool   `json:"enabled"`
			URL     string `json:"url"`
			APIKey  string `json:"api_key"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		rawURL := normalizeJellyfinURL(req.URL)
		apiKey := strings.TrimSpace(req.APIKey)

		a.mu.Lock()
		if rawURL == "" {
			a.cfg.JellyfinURL = ""
			a.cfg.JellyfinAPIKey = ""
			a.cfg.JellyfinEnabled = false
		} else {
			a.cfg.JellyfinURL = rawURL
			if apiKey != "" {
				a.cfg.JellyfinAPIKey = apiKey
			}
			a.cfg.JellyfinEnabled = req.Enabled
		}
		a.mu.Unlock()

		if err := a.saveConfig(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to save config")
			return
		}
		_ = json.NewEncoder(w).Encode(a.sanitizedJellyfinSettings())

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (a *App) handleSettingsJellyfinTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		URL    string `json:"url"`
		APIKey string `json:"api_key"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil && err != io.EOF {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
	}

	a.mu.RLock()
	targetURL := normalizeJellyfinURL(a.cfg.JellyfinURL)
	apiKey := strings.TrimSpace(a.cfg.JellyfinAPIKey)
	a.mu.RUnlock()

	if u := normalizeJellyfinURL(req.URL); u != "" {
		targetURL = u
	}
	if k := strings.TrimSpace(req.APIKey); k != "" {
		apiKey = k
	}

	if targetURL == "" || apiKey == "" {
		writeJSONError(w, http.StatusBadRequest, "Jellyfin URL or API key not saved")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), jellyfinRequestTimeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL+"/System/Info", nil)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid Jellyfin URL")
		return
	}
	setJellyfinAuthHeaders(httpReq, apiKey)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := jellyfinHTTPClient.Do(httpReq)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, sanitizeJellyfinError("Failed to connect to Jellyfin: "+err.Error(), apiKey))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "Failed to read Jellyfin response")
		return
	}

	if resp.StatusCode != http.StatusOK {
		writeJSONError(w, http.StatusBadGateway, sanitizeJellyfinError("Jellyfin returned HTTP "+http.StatusText(resp.StatusCode), apiKey))
		return
	}

	var info struct {
		ServerName string `json:"ServerName"`
		Version    string `json:"Version"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		writeJSONError(w, http.StatusBadGateway, "Invalid response from Jellyfin")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":          true,
		"server_name": info.ServerName,
		"version":     info.Version,
	})
}

func (a *App) triggerJellyfinRefresh(reason string) {
	a.mu.RLock()
	enabled := a.cfg.JellyfinEnabled
	targetURL := normalizeJellyfinURL(a.cfg.JellyfinURL)
	apiKey := strings.TrimSpace(a.cfg.JellyfinAPIKey)
	a.mu.RUnlock()

	if !enabled || targetURL == "" || apiKey == "" {
		return
	}

	now := time.Now()
	jellyfinRefreshMu.Lock()
	if !jellyfinLastRefresh.IsZero() && now.Sub(jellyfinLastRefresh) < jellyfinRefreshDebounce {
		jellyfinRefreshMu.Unlock()
		return
	}
	jellyfinLastRefresh = now
	jellyfinRefreshMu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), jellyfinRequestTimeout)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL+"/Library/Refresh", nil)
		if err != nil {
			log.Printf("[JELLYFIN] Failed to build refresh request (%s): invalid URL", reason)
			return
		}
		setJellyfinAuthHeaders(req, apiKey)

		resp, err := jellyfinHTTPClient.Do(req)
		if err != nil {
			log.Printf("[JELLYFIN] Library refresh failed (%s): %s", reason, sanitizeJellyfinError(err.Error(), apiKey))
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		log.Printf("[JELLYFIN] Library refresh (%s) -> HTTP %d", reason, resp.StatusCode)
	}()
}
