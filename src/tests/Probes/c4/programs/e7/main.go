package main

import (
	"fmt"
	"io"
	"net"
)

type link interface {
	io.ReadWriteCloser
	net.Conn
}

func shut[C link](c C) error { return c.Close() }

func main() {
	a, _ := net.Pipe()
	fmt.Println(shut(any(a).(link)))
	l := &wrap{a}
	fmt.Println(shut(l))
}

type wrap struct{ net.Conn }
