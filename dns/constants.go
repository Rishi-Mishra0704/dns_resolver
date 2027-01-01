package dns

import "errors"

// Sentinel errors returned by this package.
var (
	// Bad packets: returned while reading a reply or a client's query.
	ErrMessageTooShort = errors.New("message too short for header") // fewer than 12 bytes
	ErrIDMismatch      = errors.New("reply ID doesn't match")       // the reply isn't for the query we sent
	ErrNamePastEnd     = errors.New("name runs past end")           // the packet ends before the name does
	ErrPointerPastEnd  = errors.New("pointer runs past end")        // only the first byte of a compression pointer is there
	ErrLabelPastEnd    = errors.New("label runs past end")          // a label's length is more than the bytes left
	ErrTooManyJumps    = errors.New("too many pointers")            // a name follows more than 10 pointers, likely a loop
	ErrRecordPastEnd   = errors.New("record runs past end")         // a record or question is cut off after its name

	// Bad input: returned while building a query.
	ErrBadName = errors.New("name is not valid") // a label is empty or over 63 bytes, or the name is over 253
)

// Record types, as numbered in DNS packets.
const (
	TypeA     uint16 = 1  // IPv4 address
	TypeNS    uint16 = 2  // name server for a zone
	TypeCNAME uint16 = 5  // alias to another name
	TypeSOA   uint16 = 6  // zone details, sent with "no such record" replies
	TypeAAAA  uint16 = 28 // IPv6 address
)

// Sizes of fixed packet parts, in bytes.
const (
	HeaderSize   = 12
	QuestionTail = 4 // type + class after a question's name
)

// Response codes, from the low 4 bits of the header flags.
const (
	RCodeOK            uint16 = 0
	RCodeNameError     uint16 = 3 // name doesn't exist (NXDOMAIN)
	RCodeServerFailure uint16 = 2 // SERVFAIL
)
