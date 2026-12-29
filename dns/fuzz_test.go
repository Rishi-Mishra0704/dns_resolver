package dns

import "testing"

// FuzzParse checks that no input makes the parsers panic or lets a name end past the packet.
func FuzzParse(f *testing.F) {
	// seed with a real-looking packet so it starts from something valid
	q, err := BuildQuery(1, "www.google.com", TypeA)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(q)

	f.Fuzz(func(t *testing.T, msg []byte) {
		h, err := ParseHeader(msg)
		if err != nil {
			return
		}
		_, off, err := ReadName(msg, HeaderSize)
		if err != nil {
			return
		}
		if off > len(msg) {
			t.Fatalf("offset %d past end %d", off, len(msg))
		}
		off += QuestionTail
		for i := 0; i < int(h.ANCount); i++ {
			_, off, err = ParseRecord(msg, off)
			if err != nil {
				return
			}
		}
	})
}
