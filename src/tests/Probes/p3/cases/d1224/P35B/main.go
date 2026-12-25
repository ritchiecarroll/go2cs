// Interfaces of this package over types of packages named like golib's own names.
package main

import (
	"fmt"

	"P35B/builtin"
	"P35B/channel"
	sl "P35B/slice"
)

type namer interface{ Name() string }
type grower interface {
	namer
	Grow()
}

func show(n namer) string { return n.Name() }

func main() {
	v := sl.View{N: 1}
	var n namer = v
	var g grower = &v
	g.Grow()
	fmt.Println(1, n.Name(), show(v), show(&v), v.N, show(sl.Pair[string, int]{Key: "k"}), show(sl.Pair[int, bool]{}))

	t := builtin.Tool{ID: 1}
	n = t
	g = &t
	g.Grow()
	ns := []namer{t, &t, v, &channel.Pipe{}}
	fmt.Println(2, n.Name(), t.ID, len(ns), ns[3].Name(), channel.Describe(t), channel.Describe(v))

	p := &channel.Pipe{}
	g = p
	g.Grow()
	var cn channel.Namer = p
	_, isGrower := cn.(grower)
	_, isTool := n.(builtin.Tool)
	m := map[string]namer{"t": t, "v": v, "p": p}
	fmt.Println(3, p.Open, isGrower, isTool, m["p"].Name(), fmt.Sprintf("%T %T", n, g))
}
