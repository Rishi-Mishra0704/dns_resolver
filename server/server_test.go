package server

import (
	"dns_resolver/dns"
	"dns_resolver/resolver"
	"testing"

	"github.com/stretchr/testify/assert"
)

// askHandle sends a query for name straight to handle and parses the reply.
func askHandle(t *testing.T, name string) dns.Message {
	t.Helper()
	query, err := dns.BuildQuery(1234, name, dns.TypeA)
	assert.NoError(t, err)
	m, err := dns.ParseMessage(handle(query))
	assert.NoError(t, err)
	assert.Equal(t, uint16(1234), m.Header.ID)
	assert.True(t, m.Header.IsReply())
	return m
}

// These names are put in the cache first, so nothing here touches the network.

func TestHandleAnswersFromCache(t *testing.T) {
	cache.Set("cached.test", dns.TypeA, resolver.Result{TTL: 60, Records: []dns.Record{
		{Name: "cached.test", Type: dns.TypeCNAME, Class: 1, TTL: 60, Target: "real.test"},
		{Name: "real.test", Type: dns.TypeA, Class: 1, TTL: 60, Data: []byte{1, 2, 3, 4}},
	}})

	m := askHandle(t, "cached.test")
	assert.Equal(t, dns.RCodeOK, m.Header.RCode())
	assert.Equal(t, 2, len(m.Answers))
	assert.Equal(t, "real.test", m.Answers[0].Target)
	assert.Equal(t, []byte{1, 2, 3, 4}, m.Answers[1].Data)
}

func TestHandleNameDoesNotExist(t *testing.T) {
	cache.Set("missing.test", dns.TypeA, resolver.Result{TTL: 60, RCode: dns.RCodeNameError})

	m := askHandle(t, "missing.test")
	assert.Equal(t, dns.RCodeNameError, m.Header.RCode())
	assert.Equal(t, 0, len(m.Answers))
}

func TestHandleTruncatesBigReplies(t *testing.T) {
	res := resolver.Result{TTL: 60}
	for range 40 {
		res.Records = append(res.Records, dns.Record{Name: "big.test", Type: dns.TypeA, Class: 1, TTL: 60, Data: []byte{1, 2, 3, 4}})
	}
	cache.Set("big.test", dns.TypeA, res)

	m := askHandle(t, "big.test")
	assert.True(t, m.Header.Truncated())
	assert.Equal(t, 0, len(m.Answers))
}

func TestHandleIgnoresJunk(t *testing.T) {
	query, err := dns.BuildQuery(1, "cached.test", dns.TypeA)
	assert.NoError(t, err)

	reply := append([]byte{}, query...)
	reply[2] |= 0x80 // says it's a reply
	noQuestion := append([]byte{}, query...)
	noQuestion[5] = 0

	assert.Nil(t, handle(nil))
	assert.Nil(t, handle(query[:8]), "header cut short")
	assert.Nil(t, handle(query[:20]), "question cut short")
	assert.Nil(t, handle(reply))
	assert.Nil(t, handle(noQuestion))
}
