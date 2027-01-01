package main

import (
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const qnapCertPath = "/etc/stunnel/stunnel.pem"

var (
	allowedLAN *net.IPNet
	rateMu     sync.Mutex
	rateMap    = make(map[string]*ipAttempt)
)

type ipAttempt struct {
	failures     int
	blockedUntil time.Time
}

func init() {
	_, allowedLAN, _ = net.ParseCIDR("192.168.1.0/24")
}

func clientIP(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return net.ParseIP(host)
}

func isLocalLAN(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() {
		return true
	}
	return allowedLAN != nil && allowedLAN.Contains(ip)
}

func validAPIToken(provided, expected string) bool {
	if expected == "" || len(provided) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func isIPBlocked(ipStr string) bool {
	rateMu.Lock()
	defer rateMu.Unlock()

	entry, exists := rateMap[ipStr]
	if !exists {
		return false
	}
	if time.Now().Before(entry.blockedUntil) {
		return true
	}
	delete(rateMap, ipStr)
	return false
}

func recordAuthFailure(ipStr string) {
	rateMu.Lock()
	defer rateMu.Unlock()

	if len(rateMap) > 1000 {
		now := time.Now()
		for k, v := range rateMap {
			if now.After(v.blockedUntil) {
				delete(rateMap, k)
			}
		}
	}

	entry, exists := rateMap[ipStr]
	if !exists {
		entry = &ipAttempt{}
		rateMap[ipStr] = entry
	}
	entry.failures++
	if entry.failures >= 5 {
		entry.blockedUntil = time.Now().Add(15 * time.Minute)
		log.Printf("[SECURITY] Locked out external IP %s for 15m after %d failed token attempts", ipStr, entry.failures)
	}
}

func clearAuthFailures(ipStr string) {
	rateMu.Lock()
	delete(rateMap, ipStr)
	rateMu.Unlock()
}

func isAPIPath(p string) bool {
	cp := collapseSlashes(p)
	return strings.HasPrefix(cp, "/api/") || strings.HasPrefix(cp, "/SimpleTorrent/api/")
}

// lanOnlyHTTP restricts plain HTTP strictly to loopback and RFC1918 LAN IPs.
func lanOnlyHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLocalLAN(clientIP(r)) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if !isAPIPath(r.URL.Path) {
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("Content-Security-Policy", "default-src 'self' 'unsafe-inline' 'unsafe-eval' data: blob:; img-src 'self' data: blob: https:; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' data: https://fonts.gstatic.com; frame-ancestors 'self'")
		}
		next.ServeHTTP(w, r)
	})
}

// withStrictAccess protects the HTTPS listener (:8095).
func withStrictAccess(next http.Handler, apiToken string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		local := isLocalLAN(ip)
		isAPI := isAPIPath(r.URL.Path)

		if !isAPI {
			if !local {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		if local {
			next.ServeHTTP(w, r)
			return
		}

		ipStr := "unknown"
		if ip != nil {
			ipStr = ip.String()
		}

		if isIPBlocked(ipStr) {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		token := strings.TrimSpace(r.Header.Get("X-API-Token"))
		if !validAPIToken(token, apiToken) {
			recordAuthFailure(ipStr)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		clearAuthFailures(ipStr)

		filesFlag := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("files")))
		if filesFlag == "true" || filesFlag == "1" {
			log.Printf("[SECURITY] Blocked external disk-delete attempt from %s on %s", ipStr, r.URL.Path)
			http.Error(w, "Disk deletion disabled from external networks", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func startDualServers(httpsAddr, lanHTTPAddr string, handler http.Handler, apiToken string) error {
	go func() {
		log.Printf("Starting LAN-only HTTP server on %s", lanHTTPAddr)
		if err := http.ListenAndServe(lanHTTPAddr, lanOnlyHTTP(handler)); err != nil {
			log.Printf("[WARN] LAN HTTP server stopped: %v", err)
		}
	}()

	log.Printf("Starting hardened HTTPS server on %s using %s", httpsAddr, qnapCertPath)
	return http.ListenAndServeTLS(httpsAddr, qnapCertPath, qnapCertPath, withStrictAccess(handler, apiToken))
}
