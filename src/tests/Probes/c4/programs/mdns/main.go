package main

import (
	"fmt"

	"github.com/miekg/dns"
)

func main() {
	m := new(dns.Msg)
	m.SetQuestion("example.org.", dns.TypeA)
	m.Id = 1
	fmt.Println(m.String())
}
