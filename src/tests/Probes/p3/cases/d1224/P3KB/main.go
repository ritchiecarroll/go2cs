package main

import (
	"fmt"

	"P3KB/lib"
)

type mine struct{ n int }

func (m mine) Read() int { return m.n * 2 }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	line(1, lib.Describe())
	s := lib.Shape
	s.A = struct{ X int }{9}
	x := struct{ X int }{11}
	line(2, lib.Shape, s, x, s.A == x)
	s.A = x
	line(3, s, s.A == x)
	w := lib.New(5)
	var r interface{ Read() int } = w.R
	line(4, r.Read(), w.Sum())
	w.R = mine{21}
	h := w.H
	n := w.N
	n.N += 10
	w.N = n
	w.N.N++
	line(5, w.R.Read(), h, w.H == h, n, w.N, w.Sum())
	a, b := w.Pair()
	line(6, a, b)
	fmt.Printf("7 %T %T %T %T\n", s.A, w.H, x, w.N)
	var e any = s.A
	_, isX := e.(struct{ X int })
	_, isN := e.(struct{ N int })
	line(8, isX, isN)
	w2 := lib.WithField{N: struct{ N int }{3}, R: mine{1}}
	line(9, w2.N, w2.R.Read(), w2.H)
}
