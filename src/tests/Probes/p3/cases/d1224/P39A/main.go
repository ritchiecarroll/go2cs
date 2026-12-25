package main

import (
	"fmt"

	"P39A/lib"
)

func keep[T any](p *struct{ M T }) T { return p.M }

func Mine[T any](v T) *struct{ M T } { return &struct{ M T }{v} }

type pile[T any] struct{ Rows []struct{ C T } }

func Row[T any](v T) struct{ C T } { return struct{ C T }{v} }

func main() {
	h := lib.Hold(7)
	h.Q++
	hs := lib.Hold("s")
	var same *struct{ Q int } = h
	fmt.Println(1, h.Q, hs.Q, lib.Use(3.5), same.Q, *h == struct{ Q int }{8}, fmt.Sprintf("%T %T", h, *hs))

	p := lib.Pair(4)
	q := lib.Queue("a", "b")
	q[0].V = "z"
	var qs []struct{ V string } = q
	fmt.Println(2, p, p.V, q, len(qs), qs[1].V, p == lib.Pair(4), fmt.Sprintf("%T", q))

	b := lib.Both("k", 2.5)
	b.R *= 2
	fmt.Println(3, b, b.L, b.R, lib.Both(1, []int{2}).R, b == struct {
		L string
		R float64
	}{"k", 5})

	x := lib.NewBox(9)
	g := x.Get()
	g.W++
	x.In.W += 10
	fmt.Println(4, x, g, x.Get().W, x.In == struct{ W int }{19}, lib.NewBox("w").Get())

	w := lib.Wrap("v", 6)
	fmt.Println(5, w.V, w.I.N(), w, lib.Deep(1).D.E, lib.Deep("d"), lib.Hidden(2), lib.Alone(true), lib.Alone(true).Only)

	m := Mine(1)
	var pl pile[int]
	pl.Rows = append(pl.Rows, Row(5), struct{ C int }{6})
	fmt.Println(6, keep(m), m.M, pl, Row("r").C, pl.Rows[1] == Row(6))
}
