package dns

import (
	"encoding/binary"
)

type Header struct {
	ID, Flags, QDCount, ANCount, NSCount, ARCount uint16
}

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
