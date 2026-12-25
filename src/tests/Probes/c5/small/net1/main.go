package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	var wg sync.WaitGroup
	const n = 300
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				var b [1]byte
				c.Read(b[:])
				c.Write(b[:])
				c.Close()
			}()
		}
	}()
	cs := make([]net.Conn, n)
	for i := range cs {
		cs[i], err = net.Dial("tcp", l.Addr().String())
		if err != nil {
			panic(err)
		}
	}
	time.Sleep(300 * time.Millisecond)
	sum := 0
	for i, c := range cs {
		c.Write([]byte{byte(i)})
	}
	for _, c := range cs {
		var b [1]byte
		c.Read(b[:])
		sum += int(b[0])
		c.Close()
	}
	l.Close()
	wg.Wait()
	fmt.Println(sum)
}
