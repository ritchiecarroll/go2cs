package main

import (
	"fmt"

	"P3FE/lib"
)

type Mine lib.A
type Deep Mine

type Loc struct {
	N     int
	Cells [3]int
}

type OverLoc Loc

type LC struct {
	X int
	Y [2]int
}

type MD lib.D1

type LE struct {
	lib.A
	Extra int
}

type ME lib.Emb

var gl = Loc(Mine(lib.NewA(8)))

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func mutate(l Loc) int {
	l.Cells[0] = 111
	return l.Cells[0]
}

func e1() {
	x := Mine(lib.NewA(1))
	l := Loc(x)
	l.Cells[0] = 10
	line(1, l, x.Cells, fmt.Sprintf("%T", l))
}

func e2() {
	d := Deep(Mine(lib.NewA(2)))
	l := Loc(d)
	ol := OverLoc(d)
	ol.Cells[1] = 20
	line(2, l, ol, d.Cells)
}

func e3() {
	type inLoc struct {
		N     int
		Cells [3]int
	}
	x := Mine(lib.NewA(3))
	in := inLoc(x)
	in.Cells[2] = 30
	line(3, in, x.Cells)
}

func e4() {
	x := Mine(lib.NewA(4))
	px := &x
	xs := []Mine{x}
	f := func() Mine { return x }
	line(4, Loc(*px).N, Loc(xs[0]).Cells, Loc(f()).N, Loc((x)).N)
}

func e5() {
	md := MD(lib.D1{X: 5, Y: [2]int{1, 2}})
	lc := LC(md)
	m := map[LC]int{LC(md): 1}
	m[LC(md)]++
	line(5, lc == LC{X: 5, Y: [2]int{1, 2}}, lc, len(m), m[lc])
}

func e6() {
	me := ME(lib.Emb{A: lib.NewA(6), Extra: 1})
	le := LE(me)
	le.Cells[0] = 60
	line(6, le.N, le.Extra, le.Cells, me.Cells)
}

func g7[T any](t T, x Mine) (T, Loc) { return t, Loc(x) }

func e7() {
	t, l := g7("seven", Mine(lib.NewA(7)))
	line(7, t, l, gl)
}

func e9() {
	b := lib.B(lib.NewA(9))
	b.Cells[0] = 90
	line(9, b.First(), fmt.Sprintf("%T", b))
}

func e10() {
	x := Mine(lib.NewA(10))
	b := lib.B(x)
	b.Cells[0] = 100
	m2 := Mine(b)
	line(10, b.First(), x.Cells, m2.Cells, fmt.Sprintf("%T", m2))
}

func e11() {
	x := Mine(lib.NewA(11))
	n := mutate(Loc(x))
	var i any = Loc(x)
	x.Cells[1] = 0
	line(11, n, x.Cells, i, fmt.Sprintf("%T", i))
}

func e12() {
	x := Mine(lib.NewA(12))
	defer line(12, Loc(x), OverLoc(x))
	x.N = 0
	x.Cells[0] = 0
}

func main() {
	e1()
	e2()
	e3()
	e4()
	e5()
	e6()
	e7()
	e9()
	e10()
	e11()
	e12()
}
