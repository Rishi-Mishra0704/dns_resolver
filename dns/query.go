package dns

import (
	"bytes"
	"encoding/binary"
	"net"
	"strings"
	"time"
)

func BuildQuery(id uint16, name string) []byte {
	buf := make([]byte, 12, 512)
	binary.BigEndian.PutUint16(buf[0:], id)   // id
	binary.BigEndian.PutUint16(buf[2:], 1<<8) // id
	binary.BigEndian.PutUint16(buf[4:], 1)    // one question

	for _, label := range strings.Split(name, ".") {
		buf = append(buf, byte(len(label)))
		buf = append(buf, label...)
	}

	buf = append(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, 1) // dns type eg A, CNAME, TXT etc
	buf = binary.BigEndian.AppendUint16(buf, 1) // class
	return buf
}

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

	if n < 12 {
		return nil, ErrMessageTooShort
	}
	if !bytes.Equal(reply[0:2], query[0:2]) {
		return nil, ErrIDMismatch
	}
	return reply, nil
}
