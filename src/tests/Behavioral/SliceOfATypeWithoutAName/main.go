// A slice whose element type the caller cannot name in Go goes into a generic function under a constraint with methods, of another
// package and of this one: another package's unexported type, by pointer and by value, and a struct without a name that has the
// method from an embed. The function has the caller's slice: it sees what is stored during the call, and stores into it.
package main

import (
	"fmt"

	"SliceOfATypeWithoutAName/lib"
)

type node struct{ n string }

func (n *node) Name() string { return n.n }

type leaf struct{ n string }

func (l leaf) Name() string { return l.n }

func own[T lib.Namer](s []T, f func()) (r string) {
	f()
	for _, x := range s {
		r += x.Name() + ";"
	}
	return
}

func all[T lib.Namer](name string, s []T) {
	fmt.Println(name, lib.Join(s), own(s, func() { s[1] = s[2] }))
}

func main() {
	ps := lib.Plains("x", "y", "z")
	fmt.Println(lib.Join(ps), lib.Many(ps...), lib.Many(ps[1], ps[0]), lib.Loop(ps, func(i int) { ps[i] = ps[2] }), own(ps, func() {}))
	all("plains", lib.Plains("a", "b", "c"))

	ss := lib.Smalls(3)
	lib.Fill(ss[:2], ss[2])
	fmt.Println(lib.Join(ss), lib.Loop(ss, func(i int) { ss[i]++ }), own(ss, func() { ss[0] = 9 }), lib.First(ss) == ss[0])
	all("smalls", lib.Smalls(3))

	bs := lib.Boxes(7, 8, 9)
	fmt.Println(lib.Join(bs), lib.Many(bs[2]), own(bs, func() { bs[0] = bs[1] }))

	is := []struct{ lib.Namer }{{&lib.Item{N: "x"}}, {ps[0]}, {ss[0]}}
	fmt.Println(lib.Join(is), own(is, func() { is[1] = is[0] }), lib.First(is).Name())

	ns := []struct{ *node }{{&node{"a"}}, {&node{"b"}}}
	lib.Fill(ns[:1], struct{ *node }{ns[1].node})
	fmt.Println(lib.Join(ns), ns[0].node == ns[1].node, own(ns, func() { ns[1].node = &node{"c"} }))

	ls := []struct {
		leaf
		k int
	}{{leaf{"l"}, 1}, {leaf{"m"}, 2}}
	fmt.Println(lib.Loop(ls, func(i int) { ls[i].leaf.n += "!" }), own(ls, func() { ls[0] = ls[1] }), lib.First(ls).k)

	qs := []*struct{ *node }{{ns[0].node}, {&node{"q"}}}
	fmt.Println(lib.Join(qs), own(qs, func() { qs[0] = qs[1] }), lib.First(qs) == qs[1])
}
