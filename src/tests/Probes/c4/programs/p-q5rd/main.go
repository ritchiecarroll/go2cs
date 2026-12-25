package main

import (
	"fmt"

	"q5rd/lib"
)

type P struct {
	T lib.T
	S string
}

type H struct{ a [4]byte }

func ret(p *P) [4]byte               { return p.T.A }
func named(p *P) (r [4]byte)         { r = p.T.A; r[0]++; return }
func named2(p *P) (r [4]byte, n int) { return p.T.A, 2 }
func named3(p *P) (r [4]byte)        { defer func() { r[1] = 77 }(); return p.T.A }
func take(a [4]byte) int             { a[0] = 100; return int(a[0]) + int(a[1]) }
func anys(a any) any                 { return a }
func vr(as ...[4]byte) int           { return len(as) + int(as[0][0]) }
func gen[T any](x T) T               { return x }
func sum[E ~byte](a [4]E) (n int) {
	for _, x := range a {
		n += int(x)
	}
	return
}

type AP = lib.Prop

func main() {
	p := P{S: "x"}
	p.T.A = [4]byte{1, 2, 3, 4}
	p.T.M = [2][3]uint16{{1, 2, 3}, {4, 5, 6}}
	g := &lib.Prop{ID: lib.GUID{1, 2, 3, [8]byte{1, 2, 3, 4, 5, 6, 7, 8}}, PID: 9}
	d := p.T.A
	d[0] = 50
	fmt.Println(d, p.T.A, len(d))
	var e [4]byte
	e = p.T.A
	e[1] = 9
	fmt.Println(e, p.T.A)
	var f = p.T.A
	p.T.A[3] = 40
	fmt.Println(f, p.T.A)
	fmt.Println(ret(&p), named(&p), named3(&p), take(p.T.A), vr(p.T.A, d), p.T.A)
	fmt.Println(named2(&p))
	h := H{a: p.T.A}
	h2 := H{p.T.A}
	h.a[0], h2.a[0] = 8, 9
	fmt.Println(h, h2, p.T.A)
	m := map[[4]byte]int{p.T.A: 5}
	m[p.T.A]++
	fmt.Println(m[p.T.A], m)
	l := [][4]byte{p.T.A, d}
	l = append(l, p.T.A)
	l[0][0] = 66
	fmt.Println(l, p.T.A)
	ch := make(chan [4]byte, 1)
	ch <- p.T.A
	fmt.Println(<-ch)
	fmt.Println(anys(p.T.A), gen(p.T.A), sum(p.T.A), anys(p.T.A) == any(ret(&p)))
	x, y := p.T.A, p.T.M
	y[1][1] = 99
	fmt.Println(x, y, p.T.M)
	row := p.T.M[1]
	row[0] = 11
	fmt.Println(row, p.T.M)
	d4 := g.ID.Data4
	d4[0] = 0xff
	fmt.Printf("%x %x\n", d4, g.ID.Data4)
	func() { p.T.A[0] = 200; fmt.Println(p.T.A) }()
	func() { s := g.ID.Data4[2:]; s[0] = 201; fmt.Println(s) }()
	fmt.Println(p.T.A, g.ID.Data4)
	var gg lib.GUID
	fn := func(b byte) []byte { gg.Data4[0] = b; return gg.Data4[:2] }
	fmt.Println(fn(3), gg.Data4)
	defer fmt.Println("deferred", p.T.A)
	defer func(a [4]byte) { fmt.Println(a, p.T.A) }(p.T.A)
	p.T.A[0] = 0
	arr := [4]byte{0, 2, 3, 40}
	fmt.Println(p.T.A == arr, arr != p.T.A, p.T.A == [4]byte{0, 2, 3, 40}, p.T.A == p.T.A, p.T.A == ret(&p))
	switch p.T.A {
	case [4]byte{1}:
		fmt.Println("no")
	case arr:
		fmt.Println("arr")
	}
	switch p.T.A {
	case [4]byte{0, 2, 3, 40}:
		fmt.Println("lit")
	}
	switch arr {
	case p.T.A:
		fmt.Println("field")
	}
	cp := lib.T{N: 1, A: p.T.A, M: p.T.M}
	cp.A[0] = 5
	cp.M[0][0] = 55
	fmt.Println(cp.A, cp.M, p.T.A, p.T.M)
	pt := &p.T
	d5, n5 := pt.A, pt.N
	d5[1]++
	fmt.Println(d5, n5, pt.A, (pt.A), len(pt.A), cap(pt.M[0]))
	for i, b := range pt.A {
		fmt.Print(i, b, " ")
	}
	for i := range pt.M {
		fmt.Print(i, pt.M[i], " ")
	}
	fmt.Println()
	conv := H{a: [4]byte(pt.A)}
	conv.a[2] = 1
	fmt.Println(conv, pt.A)
	z := [2][4]byte{p.T.A, {1}}
	fmt.Println(z)
	if v := p.T.A; v[0] == 0 {
		fmt.Println("v", v)
	}
}
