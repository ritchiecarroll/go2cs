// A net/rpc server over a pipe whose methods take arrays, called with right and with wrong arguments.
package main

import (
	"errors"
	"fmt"
	"net"
	"net/rpc"

	"mr1/lib"
)

type Key [4]byte

type Args struct {
	V    [3]int
	Name string
}

type Arith struct{ calls int }

func (t *Arith) Sum(args [3]int, reply *int) error {
	t.calls++
	for _, a := range args {
		*reply += a
	}
	return nil
}
func (t *Arith) Ptr(args *[3]int, reply *[3]int) error {
	reply[0], reply[1], reply[2] = args[2], args[1], args[0]
	return nil
}
func (t *Arith) Grid(args [2][3]int, reply *[2][3]int) error {
	*reply = args
	reply[1][2] += 100
	return nil
}
func (t *Arith) Boxed(args Args, reply *Args) error {
	reply.V, reply.Name = args.V, args.Name+"!"
	reply.V[0] = -1
	return nil
}
func (t *Arith) Keyed(args Key, reply *Key) error { *reply = args; reply[3] = 9; return nil }
func (t *Arith) Fail(args [2]int, reply *int) error {
	if args[0] == 0 {
		return errors.New("first is zero")
	}
	*reply = args[1] / args[0]
	return nil
}
func (t *Arith) Calls(args int, reply *[2]int) error { reply[0], reply[1] = t.calls, args; return nil }

type Val struct{ N int }

func (v Val) VSum(args [3]int, reply *int) error {
	*reply = args[0] + args[1] + args[2] + v.N
	return nil
}
func (v Val) VGrid(args [2][3]int, reply *[2][3]int) error {
	*reply = args
	reply[0][0] = v.N
	return nil
}
func (v Val) VKeys(args []Key, reply *[2]Key) error {
	reply[0], reply[1] = args[0], args[len(args)-1]
	return nil
}

type Svc struct {
	Arith
	Val
	*lib.Far
}

type Deep struct{ *Svc }

func (d *Deep) Sum(args [5]int, reply *int) error { *reply = 500 + args[4]; return nil }

func call(client *rpc.Client, method string, args any, reply any, show func() any) {
	err := client.Call(method, args, reply)
	if err != nil {
		fmt.Printf("%-12s %v -> ERROR %v\n", method, args, err)
		return
	}
	fmt.Printf("%-12s %v -> %v\n", method, args, show())
}

func main() {
	server := rpc.NewServer()
	arith := &Arith{}
	fmt.Println("register:", server.RegisterName("Arith", arith), server.RegisterName("Val", Val{N: 5}), server.RegisterName("PVal", &Val{N: 6}),
		server.RegisterName("Svc", &Svc{Val: Val{N: 7}, Far: &lib.Far{}}), server.RegisterName("Deep", &Deep{&Svc{Val: Val{N: 8}, Far: &lib.Far{}}}), server.RegisterName("Far", &lib.Far{}))
	c1, c2 := net.Pipe()
	done := make(chan bool)
	go func() { server.ServeConn(c1); done <- true }()
	client := rpc.NewClient(c2)

	var n int
	var a3 [3]int
	var g [2][3]int
	var box Args
	var key Key
	var keys [2]Key
	var pair [2]int
	var turn [2][2]int
	reset := func() {
		n, a3, g, box, key, keys, pair, turn = 0, [3]int{}, [2][3]int{}, Args{}, Key{}, [2]Key{}, [2]int{}, [2][2]int{}
	}
	grid := [2][3]int{{1, 2, 3}, {4, 5, 6}}

	for _, svc := range []string{"Arith", "Svc", "Deep"} {
		reset()
		if svc == "Deep" {
			call(client, svc+".Sum", [5]int{1, 2, 3, 4, 5}, &n, func() any { return n })
		} else {
			call(client, svc+".Sum", [3]int{1, 2, 3}, &n, func() any { return n })
		}
		call(client, svc+".Ptr", &[3]int{7, 8, 9}, &a3, func() any { return a3 })
		call(client, svc+".Ptr", [3]int{4, 5, 6}, &a3, func() any { return a3 })
		call(client, svc+".Grid", grid, &g, func() any { return g })
		call(client, svc+".Boxed", Args{[3]int{9, 8, 7}, "box"}, &box, func() any { return box })
		call(client, svc+".Keyed", Key{1, 2, 3, 4}, &key, func() any { return key })
		call(client, svc+".Fail", [2]int{0, 6}, &n, func() any { return n })
		call(client, svc+".Fail", [2]int{2, 6}, &n, func() any { return n })
		call(client, svc+".Calls", 3, &pair, func() any { return pair })
	}
	for _, svc := range []string{"Val", "PVal", "Svc", "Deep"} {
		reset()
		call(client, svc+".VSum", [3]int{10, 20, 30}, &n, func() any { return n })
		call(client, svc+".VGrid", grid, &g, func() any { return g })
		call(client, svc+".VKeys", []Key{{1}, {2}, {3}}, &keys, func() any { return keys })
	}
	for _, svc := range []string{"Far", "Svc", "Deep"} {
		reset()
		call(client, svc+".Turn", [2][2]int{{1, 2}, {3, 4}}, &turn, func() any { return turn })
		call(client, svc+".Count", [4]string{"a", "bb", "ccc", "dddd"}, &n, func() any { return n })
	}

	fmt.Println("wrong arguments:")
	for _, svc := range []string{"Arith", "Svc", "Val"} {
		sum := svc + ".Sum"
		if svc == "Val" {
			sum = "Val.VSum"
		}
		reset()
		call(client, sum, [4]int{1, 2, 3, 4}, &n, func() any { return n })
		call(client, sum, [2]int{1, 2}, &n, func() any { return n })
		call(client, sum, []int{1, 2, 3}, &n, func() any { return n })
		call(client, sum, "three", &n, func() any { return n })
		call(client, sum, [3]string{"a", "b", "c"}, &n, func() any { return n })
		call(client, sum, [3]int8{1, 2, 3}, &n, func() any { return n })
		call(client, sum, Args{[3]int{1, 2, 3}, "x"}, &n, func() any { return n })
		call(client, sum, [3]int{5, 5, 5}, &n, func() any { return n })
	}
	reset()
	call(client, "Arith.Grid", [3][2]int{{1, 2}, {3, 4}, {5, 6}}, &g, func() any { return g })
	call(client, "Arith.Grid", [2][2]int{{1, 2}, {3, 4}}, &g, func() any { return g })
	call(client, "Svc.Grid", [][]int{{1, 2, 3}, {4, 5, 6}}, &g, func() any { return g })
	call(client, "Arith.Boxed", struct{ V [4]int }{[4]int{1, 2, 3, 4}}, &box, func() any { return box })
	call(client, "Arith.Boxed", struct{ V []int }{[]int{1, 2}}, &box, func() any { return box })
	call(client, "Arith.Keyed", [4]int{1, 2, 3, 4}, &key, func() any { return key })
	call(client, "Arith.Keyed", []byte{1, 2, 3, 4}, &key, func() any { return key })
	call(client, "Svc.Turn", [2][3]int{{1, 2, 3}, {4, 5, 6}}, &turn, func() any { return turn })
	call(client, "Arith.None", 1, &n, func() any { return n })
	call(client, "None.Sum", [3]int{1, 2, 3}, &n, func() any { return n })
	call(client, "Deep.Sum", [3]int{1, 2, 3}, &n, func() any { return n })
	reset()
	call(client, "Arith.Sum", [3]int{100, 200, 300}, &n, func() any { return n })
	call(client, "Arith.Calls", 9, &pair, func() any { return pair })

	fmt.Println("close:", client.Close())
	<-done
	fmt.Println("server ended; calls", arith.calls)
}
