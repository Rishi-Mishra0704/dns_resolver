package utils

import (
	"dns_resolver/dns"
	"fmt"
	"net"
)

func PrintRecords(section string, records []dns.Record) {
	for _, r := range records {
		switch r.Type {
		case dns.TypeA:
			fmt.Printf("[%s] %s A %s ttl=%d\n", section, r.Name, net.IP(r.Data), r.TTL)
		case dns.TypeAAAA:
			fmt.Printf("[%s] %s AAAA %s ttl=%d\n", section, r.Name, net.IP(r.Data), r.TTL)
		case dns.TypeNS:
			fmt.Printf("[%s] %s NS %s ttl=%d\n", section, r.Name, r.Target, r.TTL)
		case dns.TypeCNAME:
			fmt.Printf("[%s] %s CNAME %s ttl=%d\n", section, r.Name, r.Target, r.TTL)
		}
	}
}
