package main

import (
	"fmt"
	"net"
	"time"

	"github.com/miekg/dns"
)

func main() {
	a, z := net.Pipe()
	go z.Write([]byte{0, 3, 'a', 'b', 'c'})
	t := &dns.Transfer{Conn: &dns.Conn{Conn: a}}
	fmt.Println(t.SetReadDeadline(time.Now().Add(time.Second)))
	b := make([]byte, 8)
	n, err := t.Read(b)
	fmt.Println(n, err, string(b[:n]))
	fmt.Println(t.Close())
	_, err = t.Write([]byte("x"))
	fmt.Println(err != nil)
	m := new(dns.Msg)
	m.SetQuestion("example.com.", dns.TypeA)
	m.Id = 7
	p, err := m.Pack()
	fmt.Println(len(p), err)
	q := new(dns.Msg)
	fmt.Println(q.Unpack(p), q.Question[0].Name, q.Id)
	rr, err := dns.NewRR("example.com. 60 IN MX 10 mail.example.com.")
	fmt.Println(rr, err)
}
