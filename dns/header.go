package dns

import (
	"encoding/binary"
)

// Header is the fixed 12-byte start of a DNS message. QDCount, ANCount, NSCount and ARCount
// say how many questions, answers, authority records and additional records follow.
type Header struct {
	ID, Flags, QDCount, ANCount, NSCount, ARCount uint16
}

// ParseHeader reads the header from the first 12 bytes of msg.
func ParseHeader(msg []byte) (Header, error) {
	if len(msg) < 12 {
		return Header{}, ErrMessageTooShort
	}
	return Header{
		ID:      binary.BigEndian.Uint16(msg[0:]),
		Flags:   binary.BigEndian.Uint16(msg[2:]),
		QDCount: binary.BigEndian.Uint16(msg[4:]),
		ANCount: binary.BigEndian.Uint16(msg[6:]),
		NSCount: binary.BigEndian.Uint16(msg[8:]),
		ARCount: binary.BigEndian.Uint16(msg[10:]),
	}, nil
}

// IsReply reports whether the message is a reply and not a query.
func (h Header) IsReply() bool { return h.Flags&(1<<15) != 0 }

// Truncated reports whether the message was cut short to fit in a UDP packet.
func (h Header) Truncated() bool { return h.Flags&(1<<9) != 0 }

// RCode returns the response code.
func (h Header) RCode() uint16 { return h.Flags & 0xF } // 0 = ok, 3 = name doesn't exist
