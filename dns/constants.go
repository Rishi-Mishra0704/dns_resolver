package dns

import "errors"

var (
	ErrMessageTooShort = errors.New("message too short for header")
	ErrIDMismatch      = errors.New("reply ID doesn't match")
	ErrNamePastEnd     = errors.New("name runs past end")
	ErrPointerPastEnd  = errors.New("pointer runs past end")
	ErrLabelPastEnd    = errors.New("label runs past end")
	ErrTooManyJumps    = errors.New("too many pointers")
	ErrRecordPastEnd   = errors.New("record runs past end")

	ErrNoGlue       = errors.New("referral has no glue IPs")
	ErrTooManySteps = errors.New("too many steps")
	ErrNoAnswer     = errors.New("no answer and no referral")

	ErrNameNotFound = errors.New("name does not exist")
)

const (
	TypeA     uint16 = 1
	TypeNS    uint16 = 2
	TypeCNAME uint16 = 5
	TypeSOA   uint16 = 6
	TypeAAAA  uint16 = 28
)

const (
	HeaderSize   = 12
	QuestionTail = 4 // type + class after a question's name
)

const (
	RootServer = "198.41.0.4"
	MaxSteps   = 20
)
