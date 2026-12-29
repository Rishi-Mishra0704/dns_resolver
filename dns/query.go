package dns

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"time"
)

// BuildQuery builds a query packet with one question. The name must not end in a dot,
// and "recursion desired" is left off because we follow referrals ourselves.
func BuildQuery(id uint16, name string, qtype uint16) []byte {
	buf := make([]byte, 12, 512)
	binary.BigEndian.PutUint16(buf[0:], id) // id
	binary.BigEndian.PutUint16(buf[4:], 1)  // one question

	for _, label := range strings.Split(name, ".") {
		buf = append(buf, byte(len(label)))
		buf = append(buf, label...)
	}

	buf = append(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, qtype)
	buf = binary.BigEndian.AppendUint16(buf, 1) // class
	return buf
}

// SendQuery sends query to addr over UDP and returns the raw reply. It asks again over TCP if the reply was truncated.
func SendQuery(addr string, query []byte) ([]byte, error) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if _, err := conn.Write(query); err != nil {
		return nil, err
	}
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	reply := make([]byte, 512)

	n, err := conn.Read(reply)
	if err != nil {
		return nil, err
	}
	reply = reply[:n]

	if !bytes.Equal(reply[0:min(n, 2)], query[0:2]) {
		return nil, ErrIDMismatch
	}

	h, err := ParseHeader(reply) // also rejects anything under 12 bytes
	if err != nil {
		return nil, err
	}
	if h.Truncated() {
		return sendTCP(addr, query) // cut short: ask again over TCP
	}
	return reply, nil
}

// sendTCP sends query to addr over TCP, where each message starts with a 2-byte length.
func sendTCP(addr string, query []byte) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))

	msg := binary.BigEndian.AppendUint16(nil, uint16(len(query)))
	msg = append(msg, query...)
	if _, err := conn.Write(msg); err != nil {
		return nil, err
	}

	var size [2]byte
	if _, err := io.ReadFull(conn, size[:]); err != nil {
		return nil, err
	}
	reply := make([]byte, binary.BigEndian.Uint16(size[:]))
	if _, err := io.ReadFull(conn, reply); err != nil {
		return nil, err
	}

	if len(reply) < HeaderSize {
		return nil, ErrMessageTooShort
	}
	if !bytes.Equal(reply[0:2], query[0:2]) {
		return nil, ErrIDMismatch
	}
	return reply, nil
}
