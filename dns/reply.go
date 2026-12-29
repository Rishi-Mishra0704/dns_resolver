package dns

import (
	"encoding/binary"
	"strings"
)

type Question struct {
	Name  string
	Type  uint16
	Class uint16
}

// ParseQuestion also returns where the question ends
func ParseQuestion(msg []byte) (Question, int, error) {
	name, off, err := ReadName(msg, HeaderSize)
	if err != nil {
		return Question{}, 0, err
	}
	if off+QuestionTail > len(msg) {
		return Question{}, 0, ErrRecordPastEnd
	}
	return Question{
		Name:  name,
		Type:  binary.BigEndian.Uint16(msg[off:]),
		Class: binary.BigEndian.Uint16(msg[off+2:]),
	}, off + QuestionTail, nil
}

func BuildReply(query []byte, q Question, end int, res Result) []byte {
	buf := make([]byte, 0, 512)
	buf = append(buf, query[:end]...) // their header and question, copied back

	flags := uint16(1<<15 | 1<<7)                          // it's a reply, recursion available
	flags |= binary.BigEndian.Uint16(query[2:]) & (1 << 8) // copy their "recursion desired"
	flags |= res.RCode

	binary.BigEndian.PutUint16(buf[2:], flags)
	binary.BigEndian.PutUint16(buf[6:], uint16(len(res.Records)))
	binary.BigEndian.PutUint16(buf[8:], 0)
	binary.BigEndian.PutUint16(buf[10:], 0)

	for _, r := range res.Records {
		buf = appendRecord(buf, r, q.Name)
	}

	if len(buf) > 512 { // doesn't fit: send no answers, set truncated
		buf = buf[:end]
		binary.BigEndian.PutUint16(buf[2:], flags|1<<9)
		binary.BigEndian.PutUint16(buf[6:], 0)
	}
	return buf
}

func appendRecord(buf []byte, r Record, qname string) []byte {
	if strings.EqualFold(r.Name, qname) {
		buf = append(buf, 0xC0, HeaderSize) // the pointer trick: name is at byte 12
	} else {
		buf = appendName(buf, r.Name)
	}
	buf = binary.BigEndian.AppendUint16(buf, r.Type)
	buf = binary.BigEndian.AppendUint16(buf, r.Class)
	buf = binary.BigEndian.AppendUint32(buf, r.TTL)

	data := r.Data
	if r.Target != "" { // old pointers mean nothing in our packet, so write the name out
		data = appendName(nil, r.Target)
	}
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(data)))
	return append(buf, data...)
}

func appendName(buf []byte, name string) []byte {
	if name != "" {
		for _, label := range strings.Split(name, ".") {
			buf = append(buf, byte(len(label)))
			buf = append(buf, label...)
		}
	}
	return append(buf, 0)
}
