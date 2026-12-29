package geodrv

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang"
)

type cacheEntry struct {
	code      string
	expiresAt time.Time
}

type GeoIPService struct {
	mu     sync.RWMutex
	dbPath string
	reader *maxminddb.Reader
	cache  map[string]cacheEntry
}

func NewGeoIPService(dataDir string) *GeoIPService {
	svc := &GeoIPService{
		dbPath: filepath.Join(dataDir, "dbip-country-lite.mmdb"),
		cache:  make(map[string]cacheEntry),
	}
	_ = svc.Reload()
	return svc
}

func (s *GeoIPService) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.reader != nil {
		_ = s.reader.Close()
		s.reader = nil
	}
	if _, err := os.Stat(s.dbPath); err != nil {
		return err
	}
	r, err := maxminddb.Open(s.dbPath)
	if err != nil {
		return err
	}
	s.reader = r
	return nil
}

func (s *GeoIPService) Status() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	hasDB := s.reader != nil
	var sizeMB float64
	if st, err := os.Stat(s.dbPath); err == nil {
		sizeMB = float64(st.Size()) / 1024 / 1024
	}
	return map[string]any{
		"mmdb_ready": hasDB,
		"db_path":    s.dbPath,
		"size_mb":    fmt.Sprintf("%.2f", sizeMB),
	}
}

func IsPrivateOrLocal(ipStr string) bool {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return true
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

func (s *GeoIPService) LookupCountry(ipStr, cfCountryHeader string) string {
	ipStr = strings.TrimSpace(ipStr)
	if ipStr == "" || IsPrivateOrLocal(ipStr) {
		return "LOCAL"
	}
	cf := strings.ToUpper(strings.TrimSpace(cfCountryHeader))
	if len(cf) == 2 && cf != "XX" && cf != "T1" {
		return cf
	}

	s.mu.RLock()
	r := s.reader
	ent, cached := s.cache[ipStr]
	s.mu.RUnlock()

	if r != nil {
		ip := net.ParseIP(ipStr)
		if ip != nil {
			var rec struct {
				Country struct {
					ISOCode string `maxminddb:"iso_code"`
				} `maxminddb:"country"`
			}
			if err := r.Lookup(ip, &rec); err == nil && rec.Country.ISOCode != "" {
				return strings.ToUpper(rec.Country.ISOCode)
			}
		}
	}

	if cached && time.Now().Before(ent.expiresAt) {
		return ent.code
	}

	// Lightweight cached fallback when .mmdb is not yet downloaded
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get("http://ip-api.com/json/" + ipStr + "?fields=countryCode")
	if err == nil {
		defer resp.Body.Close()
		var out struct {
			CountryCode string `json:"countryCode"`
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out) == nil && len(out.CountryCode) == 2 {
			code := strings.ToUpper(out.CountryCode)
			s.mu.Lock()
			if len(s.cache) > 5000 {
				s.cache = make(map[string]cacheEntry)
			}
			s.cache[ipStr] = cacheEntry{code: code, expiresAt: time.Now().Add(24 * time.Hour)}
			s.mu.Unlock()
			return code
		}
	}
	return ""
}

// DownloadDBIPLite downloads the free DB-IP Country Lite MMDB database atomically.
func (s *GeoIPService) DownloadDBIPLite() error {
	now := time.Now().UTC()
	candidates := []string{
		fmt.Sprintf("https://download.db-ip.com/free/dbip-country-lite-%04d-%02d.mmdb.gz", now.Year(), int(now.Month())),
	}
	prev := now.AddDate(0, -1, 0)
	candidates = append(candidates, fmt.Sprintf("https://download.db-ip.com/free/dbip-country-lite-%04d-%02d.mmdb.gz", prev.Year(), int(prev.Month())))

	var lastErr error
	client := &http.Client{Timeout: 2 * time.Minute}
	for _, u := range candidates {
		resp, err := client.Get(u)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
			continue
		}
		gz, err := gzip.NewReader(io.LimitReader(resp.Body, 64<<20))
		if err != nil {
			resp.Body.Close()
			lastErr = err
			continue
		}
		if err := os.MkdirAll(filepath.Dir(s.dbPath), 0o750); err != nil {
			gz.Close()
			resp.Body.Close()
			return err
		}
		tmpFile, err := os.CreateTemp(filepath.Dir(s.dbPath), "dbip-*.mmdb")
		if err != nil {
			gz.Close()
			resp.Body.Close()
			return err
		}
		tmpPath := tmpFile.Name()
		_, copyErr := io.Copy(tmpFile, io.LimitReader(gz, 64<<20))
		_ = tmpFile.Close()
		_ = gz.Close()
		_ = resp.Body.Close()
		if copyErr != nil {
			_ = os.Remove(tmpPath)
			lastErr = copyErr
			continue
		}
		// Verify MMDB opens cleanly before replacing
		testR, err := maxminddb.Open(tmpPath)
		if err != nil {
			_ = os.Remove(tmpPath)
			lastErr = err
			continue
		}
		_ = testR.Close()
		_ = os.Chmod(tmpPath, 0o640)
		if err := os.Rename(tmpPath, s.dbPath); err != nil {
			_ = os.Remove(tmpPath)
			return err
		}
		return s.Reload()
	}
	if lastErr == nil {
		lastErr = errors.New("failed to download DB-IP Lite database")
	}
	return lastErr
}
