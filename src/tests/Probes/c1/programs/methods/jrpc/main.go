package main

import (
	"fmt"
	"net"
	"net/rpc"
)

type Arith struct{ calls int }

func (t *Arith) Sum(args [3]int, reply *int) error {
	t.calls++
	for _, a := range args {
		*reply += a
	}
	return nil
}

type Args struct{ V [3]int }

func (t *Arith) Boxed(args Args, reply *int) error { *reply = args.V[1]; return nil }

func main() {
	srv := rpc.NewServer()
	fmt.Println(srv.Register(&Arith{}))
	a, b := net.Pipe()
	go srv.ServeConn(a)
	c := rpc.NewClient(b)
	var r int
	fmt.Println(c.Call("Arith.Boxed", Args{[3]int{4, 5, 6}}, &r), r)
	r = 0
	fmt.Println(c.Call("Arith.Sum", [3]int{1, 2, 3}, &r), r)
}
