package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	flDetailsCacheTTL     = 6 * time.Hour
	flDetailsCacheMaxSize = 300
	flDetailsHTTPTimeout  = 4500 * time.Millisecond
	flDetailsMaxBodySz    = 2 << 20
	flDetailsUserAgent    = "SimpleTorrent/2.4 (QNAP NAS Home Media Client)"
)

var (
	flDetailsHTTPClient = &http.Client{Timeout: flDetailsHTTPTimeout}

	flHTMLTagRe    = regexp.MustCompile(`<[^>]+>`)
	flWhitespaceRe = regexp.MustCompile(`\s+`)

	flReleaseGroupRe = regexp.MustCompile(`-([A-Za-z0-9]{2,20})$`)
	flYearRe         = regexp.MustCompile(`\b(19\d{2}|20\d{2})\b`)
	flResolutionRe   = regexp.MustCompile(`(?i)\b(2160p|4k|uhd|1080p|1080i|720p|576p|480p)\b`)
	flSourceRe       = regexp.MustCompile(`(?i)\b(remux|blu-?ray|bdrip|brrip|web-?dl|webrip|hdtv|dvdrip|dvd9|dvd5|hdrip)\b`)
	flVideoCodecRe   = regexp.MustCompile(`(?i)\b(x265|h\.?265|hevc|x264|h\.?264|av1|xvid|divx)\b`)
	flAudioCodecRe   = regexp.MustCompile(`(?i)\b(truehd|atmos|dts-?hd(?:\s?ma)?|dts-?x|dts|ddp?\+?5\.1|e-?ac-?3|ac-?3|aac|flac|mp3|opus)\b`)
	flHDRRe          = regexp.MustCompile(`(?i)\b(dv|dolby\.?vision|hdr10\+|hdr10|hdr|hlg|10bit|10-bit)\b`)

	flMovieCutRe = regexp.MustCompile(`(?i)[.\s_-](?:19\d{2}|20\d{2}|S\d{1,2}(?:E\d{1,3})?|2160p|1080p|720p|576p|480p|4K|UHD|BluRay|Blu-Ray|BDRip|BRRip|WEB-?DL|WEBRip|HDTV|DVDRip|HDRip|REMUX|x264|x265|h\.?264|h\.?265|HEVC|PROPER|REPACK|EXTENDED|UNRATED|DIRECTORS\.?CUT|INTERNAL|MULTi|RO|ROMANIAN|SUBBED|DUBBED)\b.*$`)

	flGameCutRe = regexp.MustCompile(`(?i)(?:[.\s_-](?:RUNE|TENOKE|EMPRESS|CODEX|SKIDROW|RAZOR1911|FLT|FAIRLIGHT|PLAZA|GOG|FitGirl|DODI|ElAmigos|KaOs|XATAB|Repack|Update|DLC|Build[.\s_-]*\d+|v\d+(?:\.\d+)*|GOTY|Game[.\s_-]+of[.\s_-]+the[.\s_-]+Year|Complete[.\s_-]+Edition|Definitive[.\s_-]+Edition|Deluxe[.\s_-]+Edition|Ultimate[.\s_-]+Edition|Gold[.\s_-]+Edition|Collector[s]?[.\s_-]+Edition|Multi\d+|PS4|PS5|NSW|SWITCH|XBOX(?:ONE|360|SERIES)?|PC|CUSA\d+|PPSA\d+)\b.*$|-[A-Za-z0-9]{2,20}$)`)

	flAppCutRe = regexp.MustCompile(`(?i)(?:[.\s_-](?:v?\d+\.\d+(?:[.\-_]\d+)*(?:[a-z]\d*)?|x64|x86|amd64|arm64|win64|win32|windows|macos|mac|osx|linux|multilingual|multi\d*|portable|repack|crack(?:ed)?|patched|activated|keygen|patch|incl|fix|pre-?activated|full)\b.*$|-[A-Za-z0-9]{2,20}$)`)

	flAudioCutRe = regexp.MustCompile(`(?i)(?:[.\s_-](?:19\d{2}|20\d{2}|FLAC|MP3|320\s?kbps|V0|V2|CBR|VBR|WEB|CD|CDRip|Vinyl|24-?bit|16-?bit|44\.1kHz|96kHz|Lossless|OST|Deluxe|Bonus|Remastered)\b.*$|-[A-Za-z0-9]{2,20}$)`)
)

type flDetailSpec struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type FileListDetailsResponse struct {
	Source      string         `json:"source"`
	Title       string         `json:"title"`
	Subtitle    string         `json:"subtitle,omitempty"`
	Year        string         `json:"year,omitempty"`
	Rating      string         `json:"rating,omitempty"`
	Genres      []string       `json:"genres,omitempty"`
	Description string         `json:"description,omitempty"`
	Poster      string         `json:"poster,omitempty"`
	Backdrop    string         `json:"backdrop,omitempty"`
	Screenshots []string       `json:"screenshots,omitempty"`
	Specs       []flDetailSpec `json:"specs,omitempty"`
	ExternalURL string         `json:"external_url,omitempty"`
	FileListURL string         `json:"filelist_url,omitempty"`
}

type flDetailsCacheEntry struct {
	data      FileListDetailsResponse
	expiresAt time.Time
}

type flDetailsCacheStore struct {
	mu      sync.Mutex
	entries map[string]flDetailsCacheEntry
}

var flDetailsCache = &flDetailsCacheStore{
	entries: make(map[string]flDetailsCacheEntry),
}

func (c *flDetailsCacheStore) get(key string) (FileListDetailsResponse, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		return FileListDetailsResponse{}, false
	}
	entry, ok := c.entries[key]
	if !ok {
		return FileListDetailsResponse{}, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		return FileListDetailsResponse{}, false
	}
	return entry.data, true
}

func (c *flDetailsCacheStore) set(key string, val FileListDetailsResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]flDetailsCacheEntry)
	}
	now := time.Now()
	for k, v := range c.entries {
		if now.After(v.expiresAt) {
			delete(c.entries, k)
		}
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= flDetailsCacheMaxSize {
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
	c.entries[key] = flDetailsCacheEntry{
		data:      val,
		expiresAt: now.Add(flDetailsCacheTTL),
	}
}

func cleanHTMLText(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br />", "\n")
	s = strings.ReplaceAll(s, "</li>", "\n")
	s = flHTMLTagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	var out []string
	for _, ln := range lines {
		ln = strings.TrimSpace(flWhitespaceRe.ReplaceAllString(ln, " "))
		if ln != "" {
			out = append(out, ln)
		}
	}
	return strings.Join(out, "\n")
}

func normalizeIMDbID(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "0" || s == "null" {
		return ""
	}
	if fileListIMDBRegex.MatchString(s) {
		return s
	}
	if fileListDigitsRegex.MatchString(s) {
		if len(s) < 7 {
			s = strings.Repeat("0", 7-len(s)) + s
		}
		return "tt" + s
	}
	return ""
}

func normalizeSeparators(name string) string {
	s := strings.ReplaceAll(name, ".", " ")
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.TrimSpace(flWhitespaceRe.ReplaceAllString(s, " "))
	return s
}

func cleanTitleForCategory(rawName, category string) string {
	s := strings.TrimSpace(rawName)
	if s == "" {
		return ""
	}
	cat := strings.ToLower(category)
	switch {
	case strings.Contains(cat, "game") || strings.Contains(cat, "jocuri"):
		s = flGameCutRe.ReplaceAllString(s, "")
	case strings.Contains(cat, "app") || strings.Contains(cat, "soft") || strings.Contains(cat, "programe") || strings.Contains(cat, "linux") || strings.Contains(cat, "mobile"):
		s = flAppCutRe.ReplaceAllString(s, "")
	case strings.Contains(cat, "music") || strings.Contains(cat, "muzica") || strings.Contains(cat, "audio") || strings.Contains(cat, "flac") || strings.Contains(cat, "videoclip"):
		s = flAudioCutRe.ReplaceAllString(s, "")
	default:
		s = flMovieCutRe.ReplaceAllString(s, "")
	}
	s = normalizeSeparators(s)
	s = strings.Trim(s, " -–—:()[]")
	if s == "" {
		return normalizeSeparators(rawName)
	}
	return s
}

func parseReleaseSpecs(rawName string) []flDetailSpec {
	var specs []flDetailSpec
	add := func(label, val string) {
		val = strings.TrimSpace(val)
		if val != "" {
			specs = append(specs, flDetailSpec{Label: label, Value: val})
		}
	}
	if m := flResolutionRe.FindString(rawName); m != "" {
		u := strings.ToUpper(m)
		if u == "UHD" {
			u = "4K UHD"
		}
		add("Resolution", u)
	}
	if m := flSourceRe.FindString(rawName); m != "" {
		add("Source", strings.ToUpper(strings.ReplaceAll(m, "-", "")))
	}
	if m := flVideoCodecRe.FindString(rawName); m != "" {
		add("Video Codec", strings.ToUpper(strings.ReplaceAll(m, ".", "")))
	}
	if m := flAudioCodecRe.FindString(rawName); m != "" {
		add("Audio", strings.ToUpper(strings.ReplaceAll(m, ".", " ")))
	}
	if m := flHDRRe.FindString(rawName); m != "" {
		add("HDR", strings.ToUpper(strings.ReplaceAll(m, ".", " ")))
	}
	if m := flReleaseGroupRe.FindStringSubmatch(rawName); len(m) > 1 {
		add("Release Group", m[1])
	}
	return specs
}

func fetchJSON(ctx context.Context, rawURL string, dst interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", flDetailsUserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := flDetailsHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, flDetailsMaxBodySz))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

func fetchCinemeta(ctx context.Context, imdbID, preferredType string) (FileListDetailsResponse, bool) {
	types := []string{"movie", "series"}
	if preferredType == "series" {
		types = []string{"series", "movie"}
	}
	for _, typ := range types {
		var payload struct {
			Meta struct {
				Name        string   `json:"name"`
				Type        string   `json:"type"`
				Year        string   `json:"year"`
				ReleaseInfo string   `json:"releaseInfo"`
				IMDBRating  string   `json:"imdbRating"`
				Runtime     string   `json:"runtime"`
				Genres      []string `json:"genres"`
				Description string   `json:"description"`
				Poster      string   `json:"poster"`
				Background  string   `json:"background"`
				Director    []string `json:"director"`
				Cast        []string `json:"cast"`
			} `json:"meta"`
		}
		endpoint := fmt.Sprintf("https://v3-cinemeta.strem.io/meta/%s/%s.json", typ, url.PathEscape(imdbID))
		if err := fetchJSON(ctx, endpoint, &payload); err != nil {
			continue
		}
		m := payload.Meta
		if strings.TrimSpace(m.Name) == "" {
			continue
		}
		yr := strings.TrimSpace(m.Year)
		if yr == "" {
			yr = strings.TrimSpace(m.ReleaseInfo)
		}
		var specs []flDetailSpec
		if m.Runtime != "" {
			specs = append(specs, flDetailSpec{Label: "Runtime", Value: m.Runtime})
		}
		if len(m.Director) > 0 {
			specs = append(specs, flDetailSpec{Label: "Director", Value: strings.Join(m.Director, ", ")})
		}
		if len(m.Cast) > 0 {
			cast := m.Cast
			if len(cast) > 5 {
				cast = cast[:5]
			}
			specs = append(specs, flDetailSpec{Label: "Cast", Value: strings.Join(cast, ", ")})
		}
		return FileListDetailsResponse{
			Source:      "cinemeta",
			Title:       m.Name,
			Subtitle:    strings.ToUpper(typ),
			Year:        yr,
			Rating:      strings.TrimSpace(m.IMDBRating),
			Genres:      m.Genres,
			Description: cleanHTMLText(m.Description),
			Poster:      m.Poster,
			Backdrop:    m.Background,
			Specs:       specs,
			ExternalURL: "https://www.imdb.com/title/" + imdbID + "/",
		}, true
	}
	return FileListDetailsResponse{}, false
}

func fetchSteam(ctx context.Context, query string) (FileListDetailsResponse, bool) {
	if query == "" {
		return FileListDetailsResponse{}, false
	}
	var searchRes struct {
		Items []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	searchURL := "https://store.steampowered.com/api/storesearch/?term=" + url.QueryEscape(query) + "&l=english&cc=RO"
	if err := fetchJSON(ctx, searchURL, &searchRes); err != nil || len(searchRes.Items) == 0 {
		return FileListDetailsResponse{}, false
	}
	appID := searchRes.Items[0].ID
	if appID <= 0 {
		return FileListDetailsResponse{}, false
	}

	detailsURL := fmt.Sprintf("https://store.steampowered.com/api/appdetails?appids=%d&l=english", appID)
	var rawMap map[string]struct {
		Success bool `json:"success"`
		Data    struct {
			Name             string `json:"name"`
			HeaderImage      string `json:"header_image"`
			ShortDescription string `json:"short_description"`
			Developers       []string `json:"developers"`
			Publishers       []string `json:"publishers"`
			ReleaseDate      struct {
				Date string `json:"date"`
			} `json:"release_date"`
			Metacritic struct {
				Score int `json:"score"`
			} `json:"metacritic"`
			Genres []struct {
				Description string `json:"description"`
			} `json:"genres"`
			Screenshots []struct {
				PathThumbnail string `json:"path_thumbnail"`
			} `json:"screenshots"`
			PCRequirements interface{} `json:"pc_requirements"`
		} `json:"data"`
	}
	if err := fetchJSON(ctx, detailsURL, &rawMap); err != nil {
		return FileListDetailsResponse{}, false
	}
	entry, ok := rawMap[strconv.Itoa(appID)]
	if !ok || !entry.Success || entry.Data.Name == "" {
		return FileListDetailsResponse{}, false
	}
	d := entry.Data
	var genres []string
	for _, g := range d.Genres {
		if g.Description != "" {
			genres = append(genres, g.Description)
		}
	}
	var shots []string
	for i, sh := range d.Screenshots {
		if i >= 3 {
			break
		}
		if sh.PathThumbnail != "" {
			shots = append(shots, sh.PathThumbnail)
		}
	}
	var specs []flDetailSpec
	if len(d.Developers) > 0 {
		specs = append(specs, flDetailSpec{Label: "Developer", Value: strings.Join(d.Developers, ", ")})
	}
	if len(d.Publishers) > 0 {
		specs = append(specs, flDetailSpec{Label: "Publisher", Value: strings.Join(d.Publishers, ", ")})
	}
	if d.ReleaseDate.Date != "" {
		specs = append(specs, flDetailSpec{Label: "Release Date", Value: d.ReleaseDate.Date})
	}
	if reqMap, ok := d.PCRequirements.(map[string]interface{}); ok {
		if minRaw, ok := reqMap["minimum"].(string); ok && minRaw != "" {
			cleaned := cleanHTMLText(minRaw)
			if len(cleaned) > 360 {
				cleaned = cleaned[:360] + "..."
			}
			specs = append(specs, flDetailSpec{Label: "Min Requirements", Value: cleaned})
		}
	}
	rating := ""
	if d.Metacritic.Score > 0 {
		rating = fmt.Sprintf("MC %d", d.Metacritic.Score)
	}
	yr := ""
	if m := flYearRe.FindString(d.ReleaseDate.Date); m != "" {
		yr = m
	}
	return FileListDetailsResponse{
		Source:      "steam",
		Title:       d.Name,
		Subtitle:    "Steam",
		Year:        yr,
		Rating:      rating,
		Genres:      genres,
		Description: cleanHTMLText(d.ShortDescription),
		Poster:      d.HeaderImage,
		Backdrop:    d.HeaderImage,
		Screenshots: shots,
		Specs:       specs,
		ExternalURL: fmt.Sprintf("https://store.steampowered.com/app/%d/", appID),
	}, true
}

func fetchWikipedia(ctx context.Context, queries ...string) (FileListDetailsResponse, bool) {
	for _, q := range queries {
		q = strings.TrimSpace(q)
		if q == "" {
			continue
		}
		var osRes []json.RawMessage
		osURL := "https://en.wikipedia.org/w/api.php?action=opensearch&search=" + url.QueryEscape(q) + "&limit=3&format=json"
		if err := fetchJSON(ctx, osURL, &osRes); err != nil || len(osRes) < 2 {
			continue
		}
		var titles []string
		if err := json.Unmarshal(osRes[1], &titles); err != nil || len(titles) == 0 {
			continue
		}
		top := strings.TrimSpace(titles[0])
		if top == "" {
			continue
		}
		sumURL := "https://en.wikipedia.org/api/rest_v1/page/summary/" + url.PathEscape(strings.ReplaceAll(top, " ", "_"))
		var sum struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Extract     string `json:"extract"`
			Thumbnail   struct {
				Source string `json:"source"`
			} `json:"thumbnail"`
			OriginalImage struct {
				Source string `json:"source"`
			} `json:"originalimage"`
			ContentURLs struct {
				Desktop struct {
					Page string `json:"page"`
				} `json:"desktop"`
			} `json:"content_urls"`
		}
		if err := fetchJSON(ctx, sumURL, &sum); err != nil || sum.Extract == "" {
			continue
		}
		poster := sum.Thumbnail.Source
		if poster == "" {
			poster = sum.OriginalImage.Source
		}
		return FileListDetailsResponse{
			Source:      "wikipedia",
			Title:       sum.Title,
			Subtitle:    sum.Description,
			Description: cleanHTMLText(sum.Extract),
			Poster:      poster,
			ExternalURL: sum.ContentURLs.Desktop.Page,
		}, true
	}
	return FileListDetailsResponse{}, false
}

func fetchITunes(ctx context.Context, query string) (FileListDetailsResponse, bool) {
	if query == "" {
		return FileListDetailsResponse{}, false
	}
	var res struct {
		ResultCount int `json:"resultCount"`
		Results     []struct {
			ArtistName       string `json:"artistName"`
			CollectionName   string `json:"collectionName"`
			ArtworkUrl100    string `json:"artworkUrl100"`
			ReleaseDate      string `json:"releaseDate"`
			PrimaryGenreName string `json:"primaryGenreName"`
			TrackCount       int    `json:"trackCount"`
			CollectionViewURL string `json:"collectionViewUrl"`
		} `json:"results"`
	}
	apiURL := "https://itunes.apple.com/search?term=" + url.QueryEscape(query) + "&entity=album&limit=1"
	if err := fetchJSON(ctx, apiURL, &res); err != nil || len(res.Results) == 0 {
		return FileListDetailsResponse{}, false
	}
	it := res.Results[0]
	art := strings.ReplaceAll(it.ArtworkUrl100, "100x100bb", "600x600bb")
	art = strings.ReplaceAll(art, "100x100", "600x600")
	yr := ""
	if len(it.ReleaseDate) >= 4 {
		yr = it.ReleaseDate[:4]
	}
	var specs []flDetailSpec
	if it.ArtistName != "" {
		specs = append(specs, flDetailSpec{Label: "Artist", Value: it.ArtistName})
	}
	if it.TrackCount > 0 {
		specs = append(specs, flDetailSpec{Label: "Tracks", Value: strconv.Itoa(it.TrackCount)})
	}
	if it.PrimaryGenreName != "" {
		specs = append(specs, flDetailSpec{Label: "Genre", Value: it.PrimaryGenreName})
	}
	var genres []string
	if it.PrimaryGenreName != "" {
		genres = append(genres, it.PrimaryGenreName)
	}
	return FileListDetailsResponse{
		Source:      "itunes",
		Title:       it.CollectionName,
		Subtitle:    it.ArtistName,
		Year:        yr,
		Genres:      genres,
		Poster:      art,
		Specs:       specs,
		ExternalURL: it.CollectionViewURL,
	}, true
}

func fetchOpenLibrary(ctx context.Context, query string) (FileListDetailsResponse, bool) {
	if query == "" {
		return FileListDetailsResponse{}, false
	}
	var res struct {
		Docs []struct {
			Title            string   `json:"title"`
			AuthorName       []string `json:"author_name"`
			FirstPublishYear int      `json:"first_publish_year"`
			CoverI           int      `json:"cover_i"`
			Key              string   `json:"key"`
			Subject          []string `json:"subject"`
		} `json:"docs"`
	}
	apiURL := "https://openlibrary.org/search.json?q=" + url.QueryEscape(query) + "&limit=1"
	if err := fetchJSON(ctx, apiURL, &res); err != nil || len(res.Docs) == 0 {
		return FileListDetailsResponse{}, false
	}
	d := res.Docs[0]
	poster := ""
	if d.CoverI > 0 {
		poster = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg", d.CoverI)
	}
	yr := ""
	if d.FirstPublishYear > 0 {
		yr = strconv.Itoa(d.FirstPublishYear)
	}
	var specs []flDetailSpec
	if len(d.AuthorName) > 0 {
		specs = append(specs, flDetailSpec{Label: "Author", Value: strings.Join(d.AuthorName, ", ")})
	}
	genres := d.Subject
	if len(genres) > 4 {
		genres = genres[:4]
	}
	ext := ""
	if d.Key != "" {
		ext = "https://openlibrary.org" + d.Key
	}
	return FileListDetailsResponse{
		Source:      "openlibrary",
		Title:       d.Title,
		Subtitle:    strings.Join(d.AuthorName, ", "),
		Year:        yr,
		Genres:      genres,
		Poster:      poster,
		Specs:       specs,
		ExternalURL: ext,
	}, true
}

func (a *App) handleFileListDetails(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	q := r.URL.Query()
	id := strings.TrimSpace(q.Get("id"))
	rawName := strings.TrimSpace(q.Get("name"))
	category := strings.TrimSpace(q.Get("category"))
	imdb := normalizeIMDbID(q.Get("imdb"))

	if rawName == "" && imdb == "" {
		writeJSONError(w, http.StatusBadRequest, "name or imdb parameter is required")
		return
	}

	flURL := ""
	if id != "" && fileListDigitsRegex.MatchString(id) {
		flURL = "https://filelist.io/details.php?id=" + id
	}

	cacheKey := ""
	if imdb != "" {
		cacheKey = "imdb:" + imdb
	} else {
		cacheKey = "cat:" + strings.ToLower(category) + "|name:" + strings.ToLower(rawName)
	}

	if cached, ok := flDetailsCache.get(cacheKey); ok {
		if flURL != "" {
			cached.FileListURL = flURL
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cached)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), flDetailsHTTPTimeout)
	defer cancel()

	catLower := strings.ToLower(category)
	cleanTitle := cleanTitleForCategory(rawName, category)
	releaseSpecs := parseReleaseSpecs(rawName)

	var result FileListDetailsResponse
	var found bool

	switch {
	case strings.Contains(catLower, "game") || strings.Contains(catLower, "jocuri"):
		result, found = fetchSteam(ctx, cleanTitle)
		if !found {
			result, found = fetchWikipedia(ctx, cleanTitle+" video game", cleanTitle)
		}
	case strings.Contains(catLower, "app") || strings.Contains(catLower, "soft") || strings.Contains(catLower, "programe") || strings.Contains(catLower, "linux") || strings.Contains(catLower, "mobile"):
		result, found = fetchWikipedia(ctx, cleanTitle)
	case strings.Contains(catLower, "music") || strings.Contains(catLower, "muzica") || strings.Contains(catLower, "audio") || strings.Contains(catLower, "flac") || strings.Contains(catLower, "videoclip"):
		result, found = fetchITunes(ctx, cleanTitle)
		if !found {
			result, found = fetchWikipedia(ctx, cleanTitle)
		}
	case strings.Contains(catLower, "book") || strings.Contains(catLower, "carti") || strings.Contains(catLower, "ebook"):
		result, found = fetchOpenLibrary(ctx, cleanTitle)
		if !found {
			result, found = fetchWikipedia(ctx, cleanTitle)
		}
	case strings.Contains(catLower, "course") || strings.Contains(catLower, "tutorial") || strings.Contains(catLower, "curs"):
		result, found = fetchWikipedia(ctx, cleanTitle)
	default:
		prefType := "movie"
		if strings.Contains(catLower, "tv") || strings.Contains(catLower, "seriale") || strings.Contains(catLower, "k-drama") || strings.Contains(catLower, "kdrama") || strings.Contains(catLower, "anime") {
			prefType = "series"
		}
		if imdb != "" {
			result, found = fetchCinemeta(ctx, imdb, prefType)
		}
		if !found {
			result, found = fetchWikipedia(ctx, cleanTitle)
		}
	}

	if !found {
		yr := ""
		if m := flYearRe.FindString(rawName); m != "" {
			yr = m
		}
		result = FileListDetailsResponse{
			Source:   "parsed",
			Title:    cleanTitle,
			Subtitle: category,
			Year:     yr,
		}
	}

	if result.Title == "" {
		result.Title = cleanTitle
	}
	if len(releaseSpecs) > 0 {
		result.Specs = append(result.Specs, releaseSpecs...)
	}
	result.FileListURL = flURL

	flDetailsCache.set(cacheKey, result)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
