package resolver

import (
	"dns_resolver/dns"
	"encoding/binary"
	"math/rand/v2"
	"net"
	"strings"
)

// Result is the outcome of a lookup. A name that doesn't exist is a Result with an RCode, not an error.
type Result struct {
	Records []dns.Record // any CNAMEs followed, then the records asked for
	RCode   uint16       // 0 = ok, 3 = name doesn't exist
	TTL     uint32       // seconds we can cache this
}

// Resolve looks up name without using the answer cache, starting from the closest zone we already know.
func Resolve(name string, qtype uint16) (Result, error) {
	steps := 0
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	return resolve(name, qtype, &steps)
}

// resolve does the work for Resolve. steps is shared with nested name server lookups, so together
// they can't go past MaxSteps.
func resolve(name string, qtype uint16, steps *int) (Result, error) {
	zone, servers := zones.closest(name)

	var chain []dns.Record // CNAMEs followed so far

	for *steps < MaxSteps {
		*steps++
		m, err := ask(servers, name, qtype)
		if err != nil {
			return Result{}, err
		}

		// got the records
		found, aliases, last := follow(m, name, qtype)
		chain = append(chain, aliases...)
		if len(found) > 0 {
			records := append(chain, found...)
			return Result{Records: records, TTL: minTTL(records)}, nil
		}

		// name doesn't exist, or has no record of this type
		if m.Header.RCode() == dns.RCodeNameError || hasSOA(m) {
			return Result{Records: chain, RCode: m.Header.RCode(), TTL: negativeTTL(m, chain)}, nil
		}

		// alias to somewhere else: back to the root
		// 2. the alias part
		if last != name {
			name = last
			zone, servers = zones.closest(name)
			continue
		}

		next, ttl, ok := referral(m)
		if !ok {
			return Result{}, ErrNoAnswer
		}
		if next == zone || !inZone(next, zone) || !inZone(name, next) {
			return Result{}, ErrBadReferral
		}
		servers, err = nextServers(m, steps)
		if err != nil {
			return Result{}, err
		}
		zone = next
		zones.set(zone, servers, ttl)
	}
	return Result{}, ErrTooManySteps
}

// ask tries each server in turn and returns the first usable reply, or the last error if there is none.
func ask(servers []string, name string, qtype uint16) (dns.Message, error) {
	lastErr := ErrNoAnswer
	for _, server := range servers {
		query, err := dns.BuildQuery(uint16(rand.Uint32()), name, qtype)
		if err != nil {
			return dns.Message{}, err
		}
		reply, err := dns.SendQuery(net.JoinHostPort(server, "53"), query)
		if err != nil {
			lastErr = err
			continue
		}
		m, err := dns.ParseMessage(reply)
		if err != nil {
			lastErr = err
			continue
		}
		if rc := m.Header.RCode(); rc != dns.RCodeOK && rc != dns.RCodeNameError {
			lastErr = ErrServerFailed
			continue
		}
		return m, nil
	}
	return dns.Message{}, lastErr
}

// follow goes from name, through CNAMEs in this reply, to the records we want
func follow(m dns.Message, name string, qtype uint16) (found, aliases []dns.Record, last string) {
	for range MaxAliases {
		var alias *dns.Record
		for i, r := range m.Answers {
			if !strings.EqualFold(r.Name, name) {
				continue
			}
			if r.Type == qtype {
				found = append(found, r)
			} else if r.Type == dns.TypeCNAME {
				alias = &m.Answers[i]
			}
		}
		if len(found) > 0 || alias == nil {
			break
		}
		aliases = append(aliases, *alias)
		name = strings.ToLower(alias.Target)
	}
	return found, aliases, name
}

// nextServers uses glue, or looks up a name server's IP if there's none
func nextServers(m dns.Message, steps *int) ([]string, error) {
	if ips := glueIPs(m); len(ips) > 0 {
		return ips, nil
	}
	lastErr := ErrNoAnswer
	for _, ns := range m.Authority {
		if ns.Type != dns.TypeNS {
			continue
		}
		res, err := resolve(strings.ToLower(ns.Target), dns.TypeA, steps)
		if err != nil {
			lastErr = err
			continue
		}
		if ips := ipv4s(res.Records); len(ips) > 0 {
			return ips, nil
		}
		lastErr = ErrNoGlue
	}
	return nil, lastErr
}

// glueIPs returns the IPv4 addresses the reply includes for the name servers it refers to.
func glueIPs(m dns.Message) []string {
	var ips []string
	for _, ns := range m.Authority {
		if ns.Type != dns.TypeNS {
			continue
		}
		for _, r := range m.Additional {
			if strings.EqualFold(r.Name, ns.Target) {
				ips = append(ips, ipv4s([]dns.Record{r})...)
			}
		}
	}
	return ips
}

// hasSOA reports whether the authority section has an SOA record, which means there is no record to find.
func hasSOA(m dns.Message) bool {
	for _, r := range m.Authority {
		if r.Type == dns.TypeSOA {
			return true
		}
	}
	return false
}

// negativeTTL says how long to cache a "doesn't exist" reply: the smaller of the SOA's own TTL
// and the last 4 bytes of its data, but never longer than the CNAMEs in chain last.
// It returns 0 if there is no SOA.
func negativeTTL(m dns.Message, chain []dns.Record) uint32 {
	for _, r := range m.Authority {
		if r.Type == dns.TypeSOA && len(r.Data) >= 4 {
			ttl := min(r.TTL, binary.BigEndian.Uint32(r.Data[len(r.Data)-4:]))
			for _, c := range chain {
				ttl = min(ttl, c.TTL)
			}
			return ttl
		}
	}
	return 0
}

// ipv4s returns the addresses in the A records as strings, and skips other types.
func ipv4s(records []dns.Record) []string {
	var ips []string
	for _, r := range records {
		if r.Type == dns.TypeA && len(r.Data) == 4 {
			ips = append(ips, net.IP(r.Data).String())
		}
	}
	return ips
}

// minTTL returns the smallest TTL in records, which must not be empty.
func minTTL(records []dns.Record) uint32 {
	ttl := records[0].TTL
	for _, r := range records {
		ttl = min(ttl, r.TTL)
	}
	return ttl
}
