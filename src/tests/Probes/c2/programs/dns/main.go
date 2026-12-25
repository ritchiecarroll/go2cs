package main

import (
	"fmt"
	"net"
)

type Conn struct {
	net.Conn
	UDPSize uint16
}

type Transfer struct{ *Conn }

func main() {
	a, b := net.Pipe()
	t := &Transfer{&Conn{Conn: a}}
	go b.Write([]byte("hi"))
	buf := make([]byte, 2)
	n, err := t.Read(buf)
	fmt.Println(n, err, string(buf))
	fmt.Println(t.Close())
}
