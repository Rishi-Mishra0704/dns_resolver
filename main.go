package main

import (
	"dns_resolver/dns"
	"dns_resolver/metrics"
	"dns_resolver/utils"
	"fmt"
	"log"
	"os"
)

const (
	Google = "www.google.com"
	GitHub = "www.github.com" // has a CNAME
	Wiki   = "en.wikipedia.org"
)

const ADDR = "205.251.193.165:53"

const listenAddr = "127.0.0.1:53"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		go func() { log.Fatal(metrics.ServeMetrics(":2112")) }()
		log.Fatal(dns.Serve(listenAddr))
	}
	if len(os.Args) > 2 && os.Args[1] == "ask" {
		query := dns.BuildQuery(1234, os.Args[2], dns.TypeA)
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

	res, err := dns.Resolve(name, dns.TypeA)
	if err != nil {
		log.Fatal(err)
	}
	utils.PrintRecords("answer", res.Records)
	fmt.Println("rcode:", res.RCode, "ttl:", res.TTL)
}
