package main

import (
	"fmt"

	"InlineArrayFields/mreqn"
)

// An array field another package holds inline, READ as a value: a [4]byte like any other, a copy that a later write to
// the field does not reach. Each place that takes a value is here once. A func literal that slices such a field cuts
// the slice from the variable it shares with the function around it.

type keyed struct{ a [4]byte }

// owner holds a Go reference beside the foreign struct.
type owner struct {
	req  mreqn.Mreqn
	rows mreqn.Rows
	name string
}

func result(o *owner) [4]byte           { return o.req.Address }
func named2(o *owner) (r [4]byte)       { r = o.req.Address; r[0]++; return }
func tuple(o *owner) (r [4]byte, n int) { return o.req.Address, 2 }
func deferred(o *owner) (r [4]byte)     { defer func() { r[1] = 77 }(); return o.req.Address }
func take(a [4]byte) int                { a[0] = 100; return int(a[0]) + int(a[1]) }
func variadic(as ...[4]byte) int        { return len(as) + int(as[0][0]) }
func generic[T any](x T) T              { return x }
func sum[E ~byte](a [4]E) (n int) {
	for _, x := range a {
		n += int(x)
	}
	return
}

func foreignReads() {
	o := owner{name: "x"}
	o.req.Address = [4]byte{1, 2, 3, 4}
	o.rows.Cells = [2][3]uint16{{1, 2, 3}, {4, 5, 6}}

	d := o.req.Address
	d[0] = 50
	var e [4]byte
	e = o.req.Address
	e[1] = 9
	var f = o.req.Address
	o.req.Address[3] = 40
	fmt.Println("variables", d, e, f, o.req.Address, len(d))
	fmt.Println("results", result(&o), named2(&o), deferred(&o))
	fmt.Println(tuple(&o))
	fmt.Println("arguments", take(o.req.Address), variadic(o.req.Address, d), generic(o.req.Address), sum(o.req.Address), o.req.Address)

	k, k2 := keyed{a: o.req.Address}, keyed{o.req.Address}
	k.a[0], k2.a[0] = 8, 9
	m := map[[4]byte]int{o.req.Address: 5}
	m[o.req.Address]++
	l := append([][4]byte{o.req.Address, d}, o.req.Address)
	l[0][0] = 66
	ch := make(chan [4]byte, 1)
	ch <- o.req.Address
	fmt.Println("elements", k, k2, m[o.req.Address], m, l, <-ch, box(o.req.Address) == box(result(&o)))

	cells, row := o.rows.Cells, o.rows.Cells[1]
	cells[1][1], row[0] = 99, 11
	fmt.Println("nested", cells, row, o.rows.Cells)

	arr := [4]byte{1, 2, 3, 40}
	fmt.Println("compared", o.req.Address == arr, arr != o.req.Address, o.req.Address == [4]byte{1, 2, 3, 40}, o.req.Address == o.req.Multiaddr)
	switch o.req.Address {
	case [4]byte{1}:
		fmt.Println("case literal")
	case arr:
		fmt.Println("case variable")
	}
	switch arr {
	case o.req.Address:
		fmt.Println("case field")
	}

	// A struct literal's own inline field takes the field as it is.
	cp := mreqn.Mreqn{Multiaddr: o.req.Address, Ifindex: 1}
	cp.Multiaddr[0] = 5
	fmt.Println("literal", cp.Multiaddr, o.req.Address)

	p := &o.req
	g, n := p.Address, p.Ifindex
	g[1]++
	fmt.Println("pointer", g, n, p.Address, len(p.Address), cap(o.rows.Cells[0]))

	q := &mreqn.Prop{PID: 9}
	fill := func(b byte) []byte { q.Req.Address[0] = b; return q.Req.Address[:2] }
	s := fill(3)
	s[1] = 4
	var v mreqn.Mreqn
	func() { s := v.Address[1:]; s[0] = 7; fmt.Println("closure", s, v.Address) }()
	fmt.Println("slices", s, q.Req.Address, v.Address)

	defer func(a [4]byte) { fmt.Println("deferred", a, o.req.Address) }(o.req.Address)
	o.req.Address[0] = 0
}
