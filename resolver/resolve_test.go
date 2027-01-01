package resolver

import (
	"dns_resolver/dns"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNegativeTTLCappedByAliases(t *testing.T) {
	m := dns.Message{Authority: []dns.Record{{Type: dns.TypeSOA, TTL: 900, Data: []byte{0, 0, 3, 132}}}}
	assert.Equal(t, uint32(900), negativeTTL(m, nil))
	assert.Equal(t, uint32(60), negativeTTL(m, []dns.Record{{TTL: 300}, {TTL: 60}}))
}

func TestReferralNeedsNS(t *testing.T) {
	_, _, ok := referral(dns.Message{})
	assert.False(t, ok)

	zone, ttl, ok := referral(dns.Message{Authority: []dns.Record{{Name: "COM", Type: dns.TypeNS, TTL: 5}}})
	assert.True(t, ok)
	assert.Equal(t, "com", zone)
	assert.Equal(t, uint32(5), ttl)
}
