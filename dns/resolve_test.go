package dns

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNegativeTTLCappedByAliases(t *testing.T) {
	m := Message{Authority: []Record{{Type: TypeSOA, TTL: 900, Data: []byte{0, 0, 3, 132}}}}
	assert.Equal(t, uint32(900), m.negativeTTL(nil))
	assert.Equal(t, uint32(60), m.negativeTTL([]Record{{TTL: 300}, {TTL: 60}}))
}

func TestReferralNeedsNS(t *testing.T) {
	_, _, ok := Message{}.referral()
	assert.False(t, ok)

	zone, ttl, ok := Message{Authority: []Record{{Name: "COM", Type: TypeNS, TTL: 5}}}.referral()
	assert.True(t, ok)
	assert.Equal(t, "com", zone)
	assert.Equal(t, uint32(5), ttl)
}
