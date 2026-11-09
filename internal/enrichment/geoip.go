package enrichment

import (
	"log"
	"net"
	"sync"

	"github.com/oschwald/maxminddb-golang"

	"sentinel-analytics/internal/models"
)

// geoResult caches a single GeoIP lookup result.
type geoResult struct {
	Country   string
	City      string
	Latitude  float64
	Longitude float64
}

// GeoEnricher provides IP geolocation using MaxMind GeoLite2.
// It includes a bounded cache (max cacheEntries, evicting least recently used
// entries) to avoid repeated lookups for the same IP, which is common in
// brute-force attacks (~80% cache hit rate expected), while bounding memory.
type GeoEnricher struct {
	db         *maxminddb.Reader
	cache      map[string]*geoResult
	order      []string // approximate LRU order for eviction
	maxEntries int
	mu         sync.RWMutex
}

// maxCacheEntries bounds the GeoIP cache to prevent unbounded memory growth.
const maxCacheEntries = 10000

// maxmindRecord mirrors the subset of MaxMind fields we need.
type maxmindRecord struct {
	Country struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"country"`
	City struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"city"`
	Location struct {
		Latitude  float64 `maxminddb:"latitude"`
		Longitude float64 `maxminddb:"longitude"`
	} `maxminddb:"location"`
}

// NewGeoEnricher opens the MaxMind database and initializes the cache.
func NewGeoEnricher(dbPath string) (*GeoEnricher, error) {
	db, err := maxminddb.Open(dbPath)
	if err != nil {
		return nil, err
	}
	return &GeoEnricher{
		db:         db,
		cache:      make(map[string]*geoResult, 1024),
		order:      make([]string, 0, maxCacheEntries),
		maxEntries: maxCacheEntries,
	}, nil
}

// Close releases the MaxMind database handle.
func (g *GeoEnricher) Close() error {
	if g.db != nil {
		return g.db.Close()
	}
	return nil
}

// Enrich adds geolocation data to a SecurityEvent.
// Private/local IPs are handled gracefully (country = "local").
func (g *GeoEnricher) Enrich(event *models.SecurityEvent) {
	if event.IPOrigin == "" {
		return
	}

	ip := net.ParseIP(event.IPOrigin)
	if ip == nil {
		return
	}

	// Handle private/local IPs without hitting the database
	if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		event.Country = "local"
		event.City = "local"
		return
	}

	// Check cache first (RWMutex: concurrent reads, exclusive writes)
	g.mu.RLock()
	if cached, ok := g.cache[event.IPOrigin]; ok {
		g.mu.RUnlock()
		event.Country = cached.Country
		event.City = cached.City
		event.Latitude = cached.Latitude
		event.Longitude = cached.Longitude
		return
	}
	g.mu.RUnlock()

	// Lookup in MaxMind database
	var record maxmindRecord
	err := g.db.Lookup(ip, &record)
	if err != nil {
		log.Printf("[geoip] lookup failed for %s: %v", event.IPOrigin, err)
		event.Country = "unknown"
		return
	}

	result := &geoResult{
		Country:   record.Country.Names["en"],
		City:      record.City.Names["en"],
		Latitude:  record.Location.Latitude,
		Longitude: record.Location.Longitude,
	}

	// Store in cache, evicting the oldest entry if the cache is full.
	g.mu.Lock()
	if _, exists := g.cache[event.IPOrigin]; !exists {
		if len(g.cache) >= g.maxEntries {
			// Evict the oldest cached IP (front of order) to bound memory.
			if len(g.order) > 0 {
				oldest := g.order[0]
				g.order = g.order[1:]
				delete(g.cache, oldest)
			}
		}
		g.order = append(g.order, event.IPOrigin)
	}
	g.cache[event.IPOrigin] = result
	g.mu.Unlock()

	event.Country = result.Country
	event.City = result.City
	event.Latitude = result.Latitude
	event.Longitude = result.Longitude
}
