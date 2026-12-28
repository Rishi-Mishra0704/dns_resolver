package main

import (
	"dns_resolver/dns"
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

func main() {
	name := Google
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	ip, err := dns.Resolve(name)
	if err != nil {

		log.Fatal(err)
	}
	fmt.Println(name, "->", ip)
}
