package main

import (
	"dns_resolver/dns"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"os"
)

const (
	Google = "www.google.com"
	GitHub = "www.github.com" // has a CNAME
	Wiki   = "en.wikipedia.org"
)

const ADDR = "8.8.8.8:53"

func main() {
	name := Google
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	id := uint16(rand.Uint32())
	madeQuery := dns.BuildQuery(id, name)
	fmt.Printf("% x\n", madeQuery)

	reply, err := dns.SendQuery(ADDR, madeQuery)
	if err != nil {

		log.Fatal(err)

	}
	header, err := dns.ParseHeader(reply)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("% x\n", reply)
	fmt.Printf("flags: %04x\n", header.Flags)

	name, off, err := dns.ReadName(reply, 12)
	if err != nil {
		log.Fatal(err)
	}
	off += 4 // skip type and class
	fmt.Println("question:", name)

	for i := 0; i < int(header.ANCount); i++ {
		var r dns.Record
		r, off, err = dns.ParseRecord(reply, off)
		if err != nil {
			log.Fatal(err)
		}

		switch r.Type {
		case dns.TypeA:
			if len(r.Data) == 4 {
				fmt.Printf("%s A %s ttl=%d\n", r.Name, net.IP(r.Data), r.TTL)
			}
		case dns.TypeNS:
			fmt.Printf("%s NS %s ttl=%d\n", r.Name, r.Target, r.TTL)
		case dns.TypeCNAME:
			fmt.Printf("%s CNAME %s ttl=%d\n", r.Name, r.Target, r.TTL)
		}
	}
}
