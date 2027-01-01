package resolver

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestClosestZone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		z := &zoneCache{entries: make(map[string]zoneEntry)}
		z.set("com", []string{"1.1.1.1"}, 7*maxZoneTTL) // gets cut to maxZoneTTL
		z.set("github.com", []string{"2.2.2.2"}, 60)

		zone, servers := z.closest("www.github.com")
		assert.Equal(t, "github.com", zone)
		assert.Equal(t, []string{"2.2.2.2"}, servers)

		zone, _ = z.closest("notgithub.com")
		assert.Equal(t, "com", zone)

		zone, servers = z.closest("go.dev")
		assert.Equal(t, "", zone)
		assert.Equal(t, RootServers, servers)

		time.Sleep(time.Minute)
		zone, _ = z.closest("www.github.com")
		assert.Equal(t, "com", zone, "github.com expired, so go one level up")

		time.Sleep(maxZoneTTL * time.Second)
		zone, _ = z.closest("www.github.com")
		assert.Equal(t, "", zone)
	})
}

func TestInZone(t *testing.T) {
	assert.True(t, inZone("www.github.com", "github.com"))
	assert.True(t, inZone("github.com", "github.com"))
	assert.True(t, inZone("github.com", ""))
	assert.False(t, inZone("evilgithub.com", "github.com"))
	assert.False(t, inZone("com", "github.com"))
}
