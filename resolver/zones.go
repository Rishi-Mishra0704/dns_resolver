package resolver

import (
	"dns_resolver/dns"
	"strings"
	"sync"
	"time"
)

const maxZoneTTL = 3600 // server IPs can change, so recheck hourly

// zoneEntry holds the name server IPs for one zone.
type zoneEntry struct {
	servers []string
	expires time.Time
}

// zoneCache remembers which servers run which zone, so lookups can skip the root. It is safe for concurrent use.
type zoneCache struct {
	mu      sync.RWMutex
	entries map[string]zoneEntry // keyed by lowercase zone name
}

// zones is the zone cache shared by all lookups.
var zones = &zoneCache{entries: make(map[string]zoneEntry)}

// closest returns the nearest known zone that name is in, and its servers.
// It tries www.github.com, then github.com, then com, then the root.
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

// set stores the servers for zone for ttl seconds, up to maxZoneTTL.
func (z *zoneCache) set(zone string, servers []string, ttl uint32) {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.entries[zone] = zoneEntry{
		servers: servers,
		expires: time.Now().Add(time.Duration(min(ttl, maxZoneTTL)) * time.Second),
	}
}

// inZone reports whether name is zone itself or below it. Everything is in the root zone, "".
func inZone(name, zone string) bool {
	return zone == "" || name == zone || strings.HasSuffix(name, "."+zone)
}

// referral says which zone we're being sent to, and for how long that's valid.
// It returns false if the reply has no NS records.
func referral(m dns.Message) (string, uint32, bool) {
	for _, r := range m.Authority {
		if r.Type == dns.TypeNS {
			return strings.ToLower(r.Name), r.TTL, true
		}
	}
	return "", 0, false
}
