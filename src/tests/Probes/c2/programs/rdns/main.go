package main

import (
	"fmt"

	"github.com/miekg/dns"
)

func main() {
	rr, err := dns.NewRR("example.org. 3600 IN MX 10 mail.example.org.")
	fmt.Println(rr, err)
	fmt.Println((&dns.Transfer{}).Conn == nil)
}
