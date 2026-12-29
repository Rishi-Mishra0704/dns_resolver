package dns

import (
	"encoding/binary"
	"strings"
)

// ReadName reads the name at off, and returns it with the offset just after it.
// It needs the whole message because a compressed name can point back to an earlier part of the packet.
func ReadName(msg []byte, off int) (string, int, error) {
	var labels []string
	next := -1 // where to continue after the name, set at the first pointer
	jumps := 0

	for {
		if off >= len(msg) {
			return "", 0, ErrNamePastEnd
		}
		b := msg[off]

		switch {
		case b == 0: // end of name
			if next == -1 {
				next = off + 1
			}
			return strings.Join(labels, "."), next, nil

		case b&0xC0 == 0xC0: // pointer: top two bits are 11
			if off+1 >= len(msg) {
				return "", 0, ErrPointerPastEnd
			}
			if next == -1 {
				next = off + 2 // a pointer is 2 bytes and ends the name here
			}
			jumps++
			if jumps > 10 {
				return "", 0, ErrTooManyJumps
			}
			off = int(binary.BigEndian.Uint16(msg[off:]) & 0x3FFF)

		default: // length + label
			l := int(b)
			if off+1+l > len(msg) {
				return "", 0, ErrLabelPastEnd
			}
			labels = append(labels, string(msg[off+1:off+1+l]))
			off += 1 + l
		}
	}
}

// Record is one resource record from a reply.
type Record struct {
	Name   string
	Type   uint16
	Class  uint16
	TTL    uint32 // seconds
	Data   []byte // raw data, a slice of the original packet
	Target string // name the record points to, only set for NS and CNAME
}

// ParseRecord reads the record at off, and returns it with the offset just after it.
// It decodes NS and CNAME targets here because they can be compressed, which needs the whole message.
func ParseRecord(msg []byte, off int) (Record, int, error) {
	name, off, err := ReadName(msg, off)
	if err != nil {
		return Record{}, 0, err
	}
	if off+10 > len(msg) {
		return Record{}, 0, ErrRecordPastEnd
	}
	r := Record{
		Name:  name,
		Type:  binary.BigEndian.Uint16(msg[off:]),
		Class: binary.BigEndian.Uint16(msg[off+2:]),
		TTL:   binary.BigEndian.Uint32(msg[off+4:]),
	}
	rdlen := int(binary.BigEndian.Uint16(msg[off+8:]))
	off += 10
	if off+rdlen > len(msg) {
		return Record{}, 0, ErrRecordPastEnd
	}
	r.Data = msg[off : off+rdlen]
	r.Data = msg[off : off+rdlen]

	if r.Type == TypeNS || r.Type == TypeCNAME {
		target, _, err := ReadName(msg, off)
		if err != nil {
			return Record{}, 0, err
		}
		r.Target = target
	}
	return r, off + rdlen, nil

}
