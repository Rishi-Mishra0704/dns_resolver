package dns

// Message is a parsed DNS message. The questions are skipped, not kept.
type Message struct {
	Header     Header
	Answers    []Record
	Authority  []Record // NS records of a referral, or the SOA of a negative reply
	Additional []Record // extra records, such as name server IPs (glue)
}

// ParseMessage reads a whole DNS message. It fails if any record is malformed.
func ParseMessage(msg []byte) (Message, error) {
	var m Message
	var err error

	m.Header, err = ParseHeader(msg)
	if err != nil {
		return Message{}, err
	}

	off := HeaderSize
	for i := 0; i < int(m.Header.QDCount); i++ {
		_, off, err = ReadName(msg, off)
		if err != nil {
			return Message{}, err
		}
		off += QuestionTail
	}

	m.Answers, off, err = parseRecords(msg, off, m.Header.ANCount)
	if err != nil {
		return Message{}, err
	}
	m.Authority, off, err = parseRecords(msg, off, m.Header.NSCount)
	if err != nil {
		return Message{}, err
	}
	m.Additional, _, err = parseRecords(msg, off, m.Header.ARCount)
	if err != nil {
		return Message{}, err
	}
	return m, nil
}

// parseRecords reads count records starting at off, and returns them with the offset after the last one.
func parseRecords(msg []byte, off int, count uint16) ([]Record, int, error) {
	var records []Record
	for i := 0; i < int(count); i++ {
		r, next, err := ParseRecord(msg, off)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, r)
		off = next
	}
	return records, off, nil
}
