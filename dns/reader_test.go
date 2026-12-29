package dns

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReadName reads a plain name, then a compressed one that points back to it.
func TestReadName(t *testing.T) {
	msg := make([]byte, 12)
	msg = append(msg, 3, 'w', 'w', 'w', 6, 'g', 'o', 'o', 'g', 'l', 'e', 3, 'c', 'o', 'm', 0)
	msg = append(msg, 0xC0, 12)

	name, next, err := ReadName(msg, 12)
	require.NoError(t, err)
	assert.Equal(t, "www.google.com", name)
	assert.Equal(t, 28, next)

	name, next, err = ReadName(msg, 28)
	require.NoError(t, err)
	assert.Equal(t, "www.google.com", name)
	assert.Equal(t, 30, next)
}

func TestReadNameBadPackets(t *testing.T) {
	_, _, err := ReadName([]byte{0xC0, 0}, 0)
	assert.ErrorIs(t, err, ErrTooManyJumps)

	_, _, err = ReadName([]byte{5, 'a', 'b'}, 0)
	assert.ErrorIs(t, err, ErrLabelPastEnd)
}
