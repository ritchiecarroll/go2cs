package main

import (
	"fmt"
	"net"
)

type Conn struct {
	net.Conn
	N int
}

type Transfer struct {
	*Conn
	K int
}

func main() {
	a, _ := net.Pipe()
	t := &Transfer{&Conn{a, 1}, 2}
	fmt.Println(t.Close(), t.N)
}
