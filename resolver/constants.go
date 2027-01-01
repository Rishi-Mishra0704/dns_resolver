package resolver

import "errors"

// Failed lookups: returned while resolving a name.
var (
	ErrNoGlue       = errors.New("name server has no IPv4 address")  // no glue, and the last name server looked up had no IPv4 address
	ErrTooManySteps = errors.New("too many steps")                   // the lookup used up MaxSteps
	ErrNoAnswer     = errors.New("no answer and no referral")        // the reply has no records, SOA or referral
	ErrServerFailed = errors.New("server could not answer")          // the last server tried sent an rcode other than ok or name error
	ErrBadReferral  = errors.New("referral points outside the zone") // the referral leaves the zone, or gets no closer to the name

	ErrNameNotFound = errors.New("name does not exist") // never returned, a missing name is reported as RCodeNameError
)

// Limits that stop a bad domain from looping a lookup.
const (
	MaxSteps   = 20 // rounds of asking servers per lookup, shared with nested lookups
	MaxAliases = 10 // CNAMEs followed inside one reply
)

// RootServers holds the IPv4 addresses of the a, b and c root servers.
var RootServers = []string{"198.41.0.4", "170.247.170.2", "192.33.4.12"}
