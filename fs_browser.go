package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

var (
	fsShareRoot   = "/share"
	fsSMBConfPath = "/etc/config/smb.conf"
)

var systemJunkNames = map[string]bool{
	".qpkg":              true,
	".@__thumb":          true,
	".@__qini":           true,
	".@upload_cache":     true,
	".@backup_config":    true,
	".system":            true,
	".timemachine":       true,
	".versioning":        true,
	".antivirus":         true,
	".simpletorrent_tmp": true,
	".tmp":               true,
	"_.share":            true,
	"@Recycle":           true,
	"lost+found":         true,
	".Trash":             true,
	".Spotlight-V100":    true,
	".fseventsd":         true,
	".DS_Store":          true,
}

var ignoredShareNames = map[string]bool{
	"global":         true,
	"printers":       true,
	"print$":         true,
	"homes":          true,
	"homes-internal": true,
	"ipc$":           true,
}

type fsRootInfo struct {
	Category       string `json:"category"`
	Label          string `json:"label"`
	Name           string `json:"name,omitempty"`
	Path           string `json:"path"`
	SharePath      string `json:"share_path,omitempty"`
	Kind           string `json:"kind"`
	Volume         string `json:"volume"`
	FreeSpaceBytes int64  `json:"free_space_bytes"`
	FreeBytes      int64  `json:"free_bytes"`
	TotalBytes     int64  `json:"total_bytes"`
}

type fsEntry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	IsDir     bool   `json:"is_dir"`
	SizeBytes int64  `json:"size_bytes"`
	ItemCount int    `json:"item_count,omitempty"`
	Writable  *bool  `json:"writable,omitempty"`
	Modified  int64  `json:"modified"`
	ModTime   string `json:"mod_time"`
}

type resolvedRoot struct {
	Label    string
	Category string
	RawPath  string
	RealPath string
	Kind     string
}

type discoveredVolume struct {
	Label     string
	MountHint string
	RealPath  string
}

type smbShareEntry struct {
	Name      string
	Path      string
	Available bool
}

type diskUsage struct {
	TotalBytes  uint64
	UsedBytes   uint64
	FreeBytes   uint64
	UsedPercent float64
}

func statfsDiskUsage(path string) (diskUsage, bool) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return diskUsage{}, false
	}
	if stat.Bsize <= 0 {
		return diskUsage{}, false
	}
	bsize := uint64(stat.Bsize)
	totalBytes := stat.Blocks * bsize
	freeBytes := stat.Bavail * bsize
	var usedBytes uint64
	if totalBytes >= freeBytes {
		usedBytes = totalBytes - freeBytes
	}
	usedPct := 0.0
	if totalBytes > 0 {
		usedPct = float64(int((float64(usedBytes)/float64(totalBytes))*1000+0.5)) / 10.0
	}
	return diskUsage{
		TotalBytes:  totalBytes,
		UsedBytes:   usedBytes,
		FreeBytes:   freeBytes,
		UsedPercent: usedPct,
	}, true
}

func statfsFreeBytes(path string) int64 {
	du, ok := statfsDiskUsage(path)
	if !ok {
		return 0
	}
	return int64(du.FreeBytes)
}

func isSystemJunkName(name string) bool {
	if name == "" {
		return true
	}
	if strings.HasPrefix(name, ".") {
		return true
	}
	return systemJunkNames[name]
}

func isIgnoredShareName(name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, ".") || strings.HasPrefix(trimmed, "@") {
		return true
	}
	if isSystemJunkName(trimmed) {
		return true
	}
	return ignoredShareNames[strings.ToLower(trimmed)]
}

func isNASVolumeName(name string) bool {
	for _, prefix := range []string{"CACHEDEV", "MD", "ZFS"} {
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, "_DATA") && len(name) > len(prefix)+len("_DATA") {
			return true
		}
	}
	return false
}

func hasJunkRelativeSegment(rootReal, targetReal string) bool {
	rel, err := filepath.Rel(rootReal, targetReal)
	if err != nil {
		return true
	}
	if rel == "." {
		return false
	}
	for _, seg := range strings.Split(rel, string(filepath.Separator)) {
		if seg == "" || seg == "." || seg == ".." || isSystemJunkName(seg) {
			return true
		}
	}
	return false
}

func hasDotDotSegment(rawPath string) bool {
	normalized := strings.ReplaceAll(rawPath, "\\", "/")
	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func isDirWritableFast(path string) bool {
	return syscall.Access(path, 0x2) == nil
}

func discoverNASVolumes() []discoveredVolume {
	shareRoot := strings.TrimSpace(fsShareRoot)
	if shareRoot == "" {
		return nil
	}
	entries, err := os.ReadDir(shareRoot)
	if err != nil {
		return nil
	}

	type candidate struct {
		name      string
		mountHint string
		isSymlink bool
	}
	candidates := make([]candidate, 0, len(entries))
	for _, de := range entries {
		name := de.Name()
		if !isNASVolumeName(name) {
			continue
		}
		candidates = append(candidates, candidate{
			name:      name,
			mountHint: filepath.Join(shareRoot, name),
			isSymlink: de.Type()&os.ModeSymlink != 0,
		})
	}
	// Process real directories before symlinks so canonical names win when deduplicating.
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].isSymlink != candidates[j].isSymlink {
			return !candidates[i].isSymlink
		}
		return candidates[i].name < candidates[j].name
	})

	seen := make(map[string]bool)
	vols := make([]discoveredVolume, 0, len(candidates))
	for _, c := range candidates {
		realPath, err := filepath.EvalSymlinks(c.mountHint)
		if err != nil {
			continue
		}
		info, err := os.Stat(realPath)
		if err != nil || !info.IsDir() {
			continue
		}
		if seen[realPath] {
			continue
		}
		seen[realPath] = true
		vols = append(vols, discoveredVolume{
			Label:     c.name,
			MountHint: c.mountHint,
			RealPath:  realPath,
		})
	}

	sort.Slice(vols, func(i, j int) bool {
		if vols[i].Label != vols[j].Label {
			return vols[i].Label < vols[j].Label
		}
		return vols[i].RealPath < vols[j].RealPath
	})
	return vols
}

func parseSMBConfShares(confPath string) []smbShareEntry {
	if strings.TrimSpace(confPath) == "" {
		return nil
	}
	raw, err := os.ReadFile(confPath)
	if err != nil {
		return nil
	}

	var out []smbShareEntry
	var cur *smbShareEntry
	flush := func() {
		if cur != nil && cur.Available && cur.Name != "" && cur.Path != "" && !isIgnoredShareName(cur.Name) {
			out = append(out, *cur)
		}
		cur = nil
	}

	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			flush()
			secName := strings.TrimSpace(line[1 : len(line)-1])
			if secName != "" && !isIgnoredShareName(secName) {
				cur = &smbShareEntry{
					Name:      secName,
					Available: true,
				}
			}
			continue
		}
		if cur == nil {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:eq]))
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = strings.TrimSpace(val[1 : len(val)-1])
		}
		switch key {
		case "path":
			cur.Path = val
		case "available":
			switch strings.ToLower(val) {
			case "no", "false", "0":
				cur.Available = false
			case "yes", "true", "1":
				cur.Available = true
			}
		}
	}
	flush()
	return out
}

func matchEnclosingVolume(targetReal string, vols []discoveredVolume) (discoveredVolume, bool) {
	bestIdx := -1
	bestLen := -1
	for i, v := range vols {
		if isWithinRoot(v.RealPath, targetReal) && len(v.RealPath) > bestLen {
			bestLen = len(v.RealPath)
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return discoveredVolume{}, false
	}
	return vols[bestIdx], true
}

func resolveShareDisplayPath(shareName, rawPath, realPath string) string {
	shareRoot := strings.TrimSpace(fsShareRoot)
	if shareRoot != "" {
		candidate := filepath.Join(shareRoot, shareName)
		if candReal, err := filepath.EvalSymlinks(candidate); err == nil && candReal == realPath {
			return candidate
		}
	}
	cleaned := filepath.Clean(rawPath)
	if cleaned != "" && cleaned != "." {
		return cleaned
	}
	return realPath
}

func discoverShares(vols []discoveredVolume) []fsRootInfo {
	shareRoot := strings.TrimSpace(fsShareRoot)
	shareRootReal := ""
	if shareRoot != "" {
		if r, err := filepath.EvalSymlinks(shareRoot); err == nil {
			if st, sErr := os.Stat(r); sErr == nil && st.IsDir() {
				shareRootReal = r
			}
		}
	}

	seenReal := make(map[string]bool)
	shares := make([]fsRootInfo, 0)

	tryAddShare := func(name, rawPath string) {
		if isIgnoredShareName(name) || isNASVolumeName(name) {
			return
		}
		abs, err := filepath.Abs(rawPath)
		if err != nil {
			return
		}
		realPath, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return
		}
		info, err := os.Stat(realPath)
		if err != nil || !info.IsDir() {
			return
		}
		if seenReal[realPath] {
			return
		}

		volLabel := ""
		matchRoot := ""
		if len(vols) > 0 {
			vol, ok := matchEnclosingVolume(realPath, vols)
			if !ok {
				return
			}
			volLabel = vol.Label
			matchRoot = vol.RealPath
		} else if shareRootReal != "" {
			if !isWithinRoot(shareRootReal, realPath) {
				return
			}
			matchRoot = shareRootReal
			_, volLabel = extractVolumeHintAndLabel(realPath)
		} else {
			return
		}

		if realPath == matchRoot || hasJunkRelativeSegment(matchRoot, realPath) {
			return
		}

		seenReal[realPath] = true
		du, _ := statfsDiskUsage(realPath)
		freeBytes := int64(du.FreeBytes)
		shares = append(shares, fsRootInfo{
			Category:       name,
			Label:          name,
			Name:           name,
			Path:           realPath,
			SharePath:      resolveShareDisplayPath(name, rawPath, realPath),
			Kind:           "share",
			Volume:         volLabel,
			FreeSpaceBytes: freeBytes,
			FreeBytes:      freeBytes,
			TotalBytes:     int64(du.TotalBytes),
		})
	}

	// Parse smb.conf first so SMB share names win on canonical-path deduplication.
	for _, entry := range parseSMBConfShares(fsSMBConfPath) {
		tryAddShare(entry.Name, entry.Path)
	}

	if shareRoot != "" {
		if entries, err := os.ReadDir(shareRoot); err == nil {
			sort.Slice(entries, func(i, j int) bool {
				return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
			})
			for _, de := range entries {
				name := de.Name()
				if isIgnoredShareName(name) || isNASVolumeName(name) {
					continue
				}
				tryAddShare(name, filepath.Join(shareRoot, name))
			}
		}
	}

	sort.Slice(shares, func(i, j int) bool {
		li, lj := strings.ToLower(shares[i].Label), strings.ToLower(shares[j].Label)
		if li != lj {
			return li < lj
		}
		return shares[i].Path < shares[j].Path
	})
	return shares
}

func (a *App) categoriesSnapshot() map[string]string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	cats := make(map[string]string, len(a.cfg.Categories))
	for k, v := range a.cfg.Categories {
		cats[k] = v
	}
	return cats
}

// allowedVolumeRoots returns discovered NAS volume roots plus fallback roots
// for configured categories that do not sit inside a discovered NAS volume.
func (a *App) allowedVolumeRoots() []resolvedRoot {
	vols := discoverNASVolumes()
	seen := make(map[string]bool)
	roots := make([]resolvedRoot, 0, len(vols))

	for _, v := range vols {
		if seen[v.RealPath] {
			continue
		}
		seen[v.RealPath] = true
		roots = append(roots, resolvedRoot{
			Label:    v.Label,
			Category: v.Label,
			RawPath:  v.MountHint,
			RealPath: v.RealPath,
			Kind:     "volume",
		})
	}

	if len(vols) == 0 {
		for _, sh := range discoverShares(nil) {
			if seen[sh.Path] {
				continue
			}
			seen[sh.Path] = true
			roots = append(roots, resolvedRoot{
				Label:    sh.Volume,
				Category: sh.Label,
				RawPath:  sh.SharePath,
				RealPath: sh.Path,
				Kind:     "share",
			})
		}
	}

	catsMap := a.categoriesSnapshot()
	cats := make([]string, 0, len(catsMap))
	for cat := range catsMap {
		cats = append(cats, cat)
	}
	sort.Strings(cats)

	for _, cat := range cats {
		raw := strings.TrimSpace(catsMap[cat])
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
		covered := false
		for _, existing := range roots {
			if isWithinRoot(existing.RealPath, realPath) {
				covered = true
				break
			}
		}
		if covered || seen[realPath] {
			continue
		}
		seen[realPath] = true
		_, label := extractVolumeHintAndLabel(realPath)
		roots = append(roots, resolvedRoot{
			Label:    label,
			Category: cat,
			RawPath:  raw,
			RealPath: realPath,
			Kind:     "category",
		})
	}
	return roots
}

// allowedRoots preserves compatibility with existing callers by returning allowed volume roots.
func (a *App) allowedRoots() []resolvedRoot {
	return a.allowedVolumeRoots()
}

func isWithinRoot(rootReal, targetReal string) bool {
	rel, err := filepath.Rel(rootReal, targetReal)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}

func (a *App) matchCategoryForRealPath(realPath string) string {
	catsMap := a.categoriesSnapshot()
	cats := make([]string, 0, len(catsMap))
	for cat := range catsMap {
		cats = append(cats, cat)
	}
	sort.Strings(cats)

	bestCat := ""
	bestLen := -1
	for _, cat := range cats {
		raw := strings.TrimSpace(catsMap[cat])
		if raw == "" {
			continue
		}
		abs, err := filepath.Abs(raw)
		if err != nil {
			continue
		}
		catReal, err := filepath.EvalSymlinks(abs)
		if err != nil {
			continue
		}
		if isWithinRoot(catReal, realPath) && len(catReal) > bestLen {
			bestLen = len(catReal)
			bestCat = cat
		}
	}
	return bestCat
}

func (a *App) validatePathInRootsWithVolume(rawPath string) (cleanRealPath string, matchedCategory string, rootRealPath string, volumeLabel string, err error) {
	if rawPath == "" || strings.ContainsRune(rawPath, 0) {
		return "", "", "", "", errors.New("invalid empty or null-byte path")
	}
	if !filepath.IsAbs(rawPath) {
		return "", "", "", "", errors.New("path must be absolute")
	}
	if hasDotDotSegment(rawPath) {
		return "", "", "", "", errors.New("path traversal segments are not allowed")
	}
	cleaned := filepath.Clean(rawPath)
	realPath, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return "", "", "", "", fmt.Errorf("path does not exist or cannot be resolved: %w", err)
	}

	roots := a.allowedVolumeRoots()
	bestIdx := -1
	bestLen := -1
	for i, r := range roots {
		if isWithinRoot(r.RealPath, realPath) && len(r.RealPath) > bestLen {
			bestLen = len(r.RealPath)
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return "", "", "", "", errors.New("path is outside allowed NAS root directories")
	}
	root := roots[bestIdx]
	if hasJunkRelativeSegment(root.RealPath, realPath) {
		return "", "", "", "", errors.New("access to system or hidden directory is not allowed")
	}

	matchedCategory = a.matchCategoryForRealPath(realPath)
	if matchedCategory == "" {
		matchedCategory = root.Category
	}
	return realPath, matchedCategory, root.RealPath, root.Label, nil
}

func (a *App) validatePathInRoots(rawPath string) (cleanRealPath string, matchedCategory string, rootRealPath string, err error) {
	cleanRealPath, matchedCategory, rootRealPath, _, err = a.validatePathInRootsWithVolume(rawPath)
	return cleanRealPath, matchedCategory, rootRealPath, err
}

func isAllowedResolvedEntry(targetReal string, roots []resolvedRoot) bool {
	bestIdx := -1
	bestLen := -1
	for i, r := range roots {
		if isWithinRoot(r.RealPath, targetReal) && len(r.RealPath) > bestLen {
			bestLen = len(r.RealPath)
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return false
	}
	return !hasJunkRelativeSegment(roots[bestIdx].RealPath, targetReal)
}

func validateFolderName(name string) error {
	if name == "" || strings.TrimSpace(name) == "" {
		return errors.New("folder name cannot be empty")
	}
	if name == "." || name == ".." {
		return errors.New("invalid folder name")
	}
	if strings.ContainsAny(name, "/\\") || strings.ContainsRune(name, 0) {
		return errors.New("folder name contains illegal path characters")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return errors.New("folder name contains control characters")
		}
	}
	if isSystemJunkName(name) {
		return errors.New("folder name is reserved or hidden")
	}
	return nil
}

func countNonJunkItems(dirPath string) int {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if !isSystemJunkName(e.Name()) {
			count++
		}
	}
	return count
}

func (a *App) handleFsRoots(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	catsMap := a.categoriesSnapshot()
	vols := discoverNASVolumes()
	shares := discoverShares(vols)
	volumesDTO := a.getStorageVolumes()
	if volumesDTO == nil {
		volumesDTO = make([]StorageVolumeDTO, 0)
	}

	catNames := make([]string, 0, len(catsMap))
	for cat := range catsMap {
		catNames = append(catNames, cat)
	}
	sort.Strings(catNames)

	categoryRoots := make([]fsRootInfo, 0, len(catNames))
	for _, cat := range catNames {
		raw := strings.TrimSpace(catsMap[cat])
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
		volLabel := ""
		if v, ok := matchEnclosingVolume(realPath, vols); ok {
			volLabel = v.Label
		} else {
			_, volLabel = extractVolumeHintAndLabel(realPath)
		}
		du, _ := statfsDiskUsage(realPath)
		freeBytes := int64(du.FreeBytes)
		categoryRoots = append(categoryRoots, fsRootInfo{
			Category:       cat,
			Label:          cat,
			Path:           realPath,
			Kind:           "category",
			Volume:         volLabel,
			FreeSpaceBytes: freeBytes,
			FreeBytes:      freeBytes,
			TotalBytes:     int64(du.TotalBytes),
		})
	}

	seenRoots := make(map[string]bool)
	roots := make([]fsRootInfo, 0, len(categoryRoots)+len(shares)+len(vols))
	appendUnique := func(item fsRootInfo) {
		if seenRoots[item.Path] {
			return
		}
		seenRoots[item.Path] = true
		roots = append(roots, item)
	}
	for _, cr := range categoryRoots {
		appendUnique(cr)
	}
	for _, sh := range shares {
		appendUnique(sh)
	}
	for _, v := range volumesDTO {
		if v.Kind != "volume" || v.Path == "" {
			continue
		}
		appendUnique(fsRootInfo{
			Category:       v.Label,
			Label:          v.Label,
			Name:           v.Label,
			Path:           v.Path,
			SharePath:      v.MountHint,
			Kind:           "volume",
			Volume:         v.Label,
			FreeSpaceBytes: int64(v.FreeBytes),
			FreeBytes:      int64(v.FreeBytes),
			TotalBytes:     int64(v.TotalBytes),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"roots":          roots,
		"categories":     catsMap,
		"volumes":        volumesDTO,
		"shares":         shares,
		"category_roots": categoryRoots,
	})
}

func (a *App) handleFsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rawPath := r.URL.Query().Get("path")
	cleanReal, rootCat, rootReal, volLabel, err := a.validatePathInRootsWithVolume(rawPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	st, err := os.Stat(cleanReal)
	if err != nil || !st.IsDir() {
		http.Error(w, "Path is not a readable directory", http.StatusBadRequest)
		return
	}

	dirEntries, err := os.ReadDir(cleanReal)
	if err != nil {
		http.Error(w, "Failed to read directory", http.StatusInternalServerError)
		return
	}

	allowedRoots := a.allowedVolumeRoots()
	dirs := make([]fsEntry, 0, len(dirEntries))
	files := make([]fsEntry, 0, len(dirEntries))

	for _, de := range dirEntries {
		name := de.Name()
		if isSystemJunkName(name) {
			continue
		}
		fullPath := filepath.Join(cleanReal, name)
		info, infoErr := de.Info()
		if infoErr != nil {
			continue
		}
		isDir := de.IsDir()
		if info.Mode()&os.ModeSymlink != 0 {
			targetReal, sErr := filepath.EvalSymlinks(fullPath)
			if sErr != nil {
				continue
			}
			if !isAllowedResolvedEntry(targetReal, allowedRoots) {
				continue
			}
			targetInfo, sErr := os.Stat(targetReal)
			if sErr != nil {
				continue
			}
			isDir = targetInfo.IsDir()
			info = targetInfo
		}

		mod := info.ModTime()
		if isDir {
			writable := isDirWritableFast(fullPath)
			dirs = append(dirs, fsEntry{
				Name:      name,
				Path:      fullPath,
				IsDir:     true,
				SizeBytes: 0,
				ItemCount: countNonJunkItems(fullPath),
				Writable:  &writable,
				Modified:  mod.Unix(),
				ModTime:   mod.UTC().Format(time.RFC3339),
			})
		} else if info.Mode().IsRegular() {
			files = append(files, fsEntry{
				Name:      name,
				Path:      fullPath,
				IsDir:     false,
				SizeBytes: info.Size(),
				Modified:  mod.Unix(),
				ModTime:   mod.UTC().Format(time.RFC3339),
			})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	entries := make([]fsEntry, 0, len(dirs)+len(files))
	entries = append(entries, dirs...)
	entries = append(entries, files...)

	canGoUp := cleanReal != rootReal
	parent := ""
	if canGoUp {
		parent = filepath.Dir(cleanReal)
	}

	du, _ := statfsDiskUsage(cleanReal)
	freeBytes := int64(du.FreeBytes)
	totalBytes := int64(du.TotalBytes)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"path":             cleanReal,
		"parent":           parent,
		"can_go_up":        canGoUp,
		"root_category":    rootCat,
		"root_path":        rootReal,
		"volume":           volLabel,
		"free_space_bytes": freeBytes,
		"free_bytes":       freeBytes,
		"total_bytes":      totalBytes,
		"entries":          entries,
		"dirs":             dirs,
		"files":            files,
	})
}

func (a *App) handleFsMkdir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ParentPath string `json:"parent_path"`
		Name       string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := validateFolderName(req.Name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	parentReal, _, _, err := a.validatePathInRoots(req.ParentPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	parentInfo, err := os.Stat(parentReal)
	if err != nil || !parentInfo.IsDir() {
		http.Error(w, "Parent path is not a directory", http.StatusBadRequest)
		return
	}

	targetPath := filepath.Join(parentReal, req.Name)
	if _, err := os.Lstat(targetPath); err == nil {
		http.Error(w, "Directory already exists", http.StatusConflict)
		return
	}
	if err := os.Mkdir(targetPath, 0775); err != nil {
		if os.IsExist(err) {
			http.Error(w, "Directory already exists", http.StatusConflict)
			return
		}
		http.Error(w, "Failed to create directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var mod time.Time
	if info, err := os.Stat(targetPath); err == nil {
		mod = info.ModTime()
	} else {
		mod = time.Now()
	}
	writable := true

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(fsEntry{
		Name:      req.Name,
		Path:      targetPath,
		IsDir:     true,
		SizeBytes: 0,
		ItemCount: 0,
		Writable:  &writable,
		Modified:  mod.Unix(),
		ModTime:   mod.UTC().Format(time.RFC3339),
	})
}
