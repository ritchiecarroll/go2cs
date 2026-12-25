package main

import "fmt"

type P struct {
	A [2]int
	N int
	X int
}
type Q struct {
	In P
	N  int
}
type G[T any] struct {
	A [2]T
	N int
	X T
}
type H struct{ N, X int }

func gen[T any](a, b G[T], x T) {
	s := a
	s, s.X = b, x
	fmt.Println("gen", s)
	s = a
	s.X, s = x, b
	fmt.Println("gen rev", s)
	p := &s
	*p, p.X = a, x
	fmt.Println("gen ptr", s)
	p.X, *p = x, a
	fmt.Println("gen ptr rev", s)
}

func gen2[T any](a, b G[T], x T) {
	s := a
	s, s.X = b, x
	fmt.Println("gen2", s)
}

func set(p *int) { *p++ }

func main() {
	a, b := P{[2]int{1, 2}, 3, 4}, P{[2]int{5, 6}, 7, 8}
	s := a
	s, s.X = b, 9
	fmt.Println("plain", s)
	s.X, s = 9, a
	fmt.Println("plain rev", s)
	q := Q{a, 1}
	q.In, q.In.X = b, 9
	fmt.Println("nested", q)
	q, q.In.A[0] = Q{a, 2}, 9
	fmt.Println("nested arr", q)
	h := H{1, 2}
	h, h.X = H{3, 4}, 9
	fmt.Println("noarr", h)
	h2 := H{1, 2}
	h2, h2.X = H{3, 4}, 9
	set(&h2.N)
	fmt.Println("noarr boxed", h2)
	t := a
	t, t.X = b, 9
	set(&t.N)
	fmt.Println("boxed", t)
	arr := []P{a, b}
	arr[0], arr[0].X = arr[1], 9
	fmt.Println("slice", arr)
	ar := [2]int{1, 2}
	ar, ar[1] = [2]int{3, 4}, 9
	fmt.Println("array", ar)
	arb := [2]int{1, 2}
	arb, arb[1] = [2]int{3, 4}, 9
	set(&arb[0])
	fmt.Println("array boxed", arb)
	pp := &a
	*pp, pp.X = b, 9
	fmt.Println("ptr", a)
	i := 0
	l := []int{1, 2, 3}
	i, l[i] = 2, 9
	fmt.Println("idx", i, l)
	l, l[0] = []int{7, 8}, 9
	fmt.Println("sl", l)
	pp, pp.X = &b, 11
	fmt.Println("pp", a, b, *pp)
	gen(G[int]{[2]int{1, 2}, 3, 4}, G[int]{[2]int{5, 6}, 7, 8}, 9)
	gen2(G[int]{[2]int{1, 2}, 3, 4}, G[int]{[2]int{5, 6}, 7, 8}, 9)
	gen2(G[string]{[2]string{"1", "2"}, 3, "4"}, G[string]{[2]string{"5", "6"}, 7, "8"}, "9")
}
