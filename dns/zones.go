package dns

import (
	"strings"
	"sync"
	"time"
)

const maxZoneTTL = 3600 // server IPs can change, so recheck hourly

type zoneEntry struct {
	servers []string
	expires time.Time
}

type zoneCache struct {
	mu      sync.RWMutex
	entries map[string]zoneEntry
}

var zones = &zoneCache{entries: make(map[string]zoneEntry)}

// closest tries www.github.com, then github.com, then com, then the root
func (z *zoneCache) closest(name string) (string, []string) {
	z.mu.RLock()
	defer z.mu.RUnlock()

	now := time.Now()
	for zone := name; zone != ""; {
		if e, ok := z.entries[zone]; ok && now.Before(e.expires) {
			return zone, e.servers
		}
		_, zone, _ = strings.Cut(zone, ".")
	}
	return "", RootServers
}

func (z *zoneCache) set(zone string, servers []string, ttl uint32) {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.entries[zone] = zoneEntry{
		servers: servers,
		expires: time.Now().Add(time.Duration(min(ttl, maxZoneTTL)) * time.Second),
	}
}

func inZone(name, zone string) bool {
	return zone == "" || name == zone || strings.HasSuffix(name, "."+zone)
}

// referral says which zone we're being sent to, and for how long that's valid
func (m Message) referral() (string, uint32) {
	for _, r := range m.Authority {
		if r.Type == TypeNS {
			return strings.ToLower(r.Name), r.TTL
		}
	}
	return "", 0
}
