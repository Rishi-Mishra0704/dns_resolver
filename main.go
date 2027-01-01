// Command dns_resolver looks up a name from the root servers, runs the DNS server ("serve"),
// or sends a query to that running server ("ask").
package main

import (
	"dns_resolver/dns"
	"dns_resolver/metrics"
	"dns_resolver/resolver"
	"dns_resolver/server"
	"dns_resolver/utils"
	"fmt"
	"log"
	"os"
)

// Sample names to look up.
const (
	Google = "www.google.com" // used when no name is given
	GitHub = "www.github.com" // has a CNAME
	Wiki   = "en.wikipedia.org"
)

// Server addresses.
const (
	ADDR = "205.251.193.165:53" // not used

	listenAddr = "127.0.0.1:53" // where "serve" listens and "ask" sends
)

// main runs "serve", "ask <name>", or a direct lookup of the name given.
func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		go func() { log.Fatal(metrics.ServeMetrics(":2112")) }()
		log.Fatal(server.Serve(listenAddr))
	}
	if len(os.Args) > 1 && os.Args[1] == "ask" {
		if len(os.Args) < 3 {
			log.Fatal("usage: dns_resolver ask <name>")
		}
		query, err := dns.BuildQuery(1234, os.Args[2], dns.TypeA)
		if err != nil {
			log.Fatal(err)
		}
		reply, err := dns.SendQuery(listenAddr, query)
		if err != nil {
			log.Fatal(err)
		}
		m, err := dns.ParseMessage(reply)
		if err != nil {
			log.Fatal(err)
		}
		utils.PrintRecords("answer", m.Answers)
		fmt.Println("rcode:", m.Header.RCode())
		return
	}

	name := Google
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	res, err := resolver.Resolve(name, dns.TypeA)
	if err != nil {
		log.Fatal(err)
	}
	utils.PrintRecords("answer", res.Records)
	fmt.Println("rcode:", res.RCode, "ttl:", res.TTL)
}
