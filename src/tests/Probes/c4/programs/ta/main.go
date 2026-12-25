package main

import (
	"fmt"
	"net"
	"time"
)

type Duration struct {
	time.Duration
	N int
}
type D2 Duration
type Conn struct {
	net.Conn
	N int
}
type C2 Conn
type H struct{ D2 }

func main() {
	d := D2{time.Second, 1}
	fmt.Println(d.Duration, d.N, C2{}.Conn == nil)
	d.Duration++
	h := H{d}
	fmt.Println(h.Duration, h.D2.Duration, h.N)
	p := &d.Duration
	*p = 5
	fmt.Println(d.Duration)
}
