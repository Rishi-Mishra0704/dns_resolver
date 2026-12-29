package dns

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildQueryNames(t *testing.T) {
	for name, want := range map[string][]byte{
		"":   {0, 0, 1, 0, 1},
		".":  {0, 0, 1, 0, 1},
		"a":  {1, 'a', 0, 0, 1, 0, 1},
		"a.": {1, 'a', 0, 0, 1, 0, 1},
	} {
		q, err := BuildQuery(1, name, TypeA)
		require.NoError(t, err, name)
		assert.Equal(t, want, q[HeaderSize:], name)
	}

	_, err := BuildQuery(1, strings.Repeat("a", 63)+".com", TypeA)
	assert.NoError(t, err)

	for _, name := range []string{"a..b", ".a", strings.Repeat("a", 64) + ".com", strings.Repeat("a.", 127) + "a"} {
		_, err := BuildQuery(1, name, TypeA)
		assert.ErrorIs(t, err, ErrBadName, name)
	}
}
