package main

import "fmt"

type two struct {
	A, B int
	C    [2]int
}
type gen[E any] struct {
	A, B E
}

func ptrG[E any](p *gen[E], v E) { *p, p.A = *p, v }
func varG[E any](g, h gen[E], v E) gen[E] { g, g.B = h, v; return g }
func swapG[E any](p *gen[E], h gen[E]) gen[E] { p.A, *p = p.B, h; return *p }
func arrG[E any](a, b [2]E, v E) [2]E { a, a[1] = b, v; return a }

func main() {
	s, t := two{1, 2, [2]int{3, 4}}, two{5, 6, [2]int{7, 8}}
	s, s.A = t, 9
	fmt.Println(s)
	s.B, s = 10, two{1, 2, [2]int{3, 4}}
	fmt.Println(s)
	s, s.C[1] = t, 11
	fmt.Println(s, t)
	s.C, s.C[0] = [2]int{1, 2}, 12
	fmt.Println(s)
	p := &s
	*p, p.A = t, 13
	fmt.Println(*p, t)
	a := [2]int{1, 2}
	a, a[0] = [2]int{3, 4}, 14
	fmt.Println(a)
	a[1], a = 15, [2]int{5, 6}
	fmt.Println(a)
	l := []two{t, t}
	l[0], l[0].B = two{}, 16
	fmt.Println(l)
	g := gen[int]{1, 2}
	ptrG(&g, 17)
	fmt.Println(g, varG(g, gen[int]{3, 4}, 18), swapG(&g, gen[int]{5, 6}), arrG([2]int{1, 2}, [2]int{3, 4}, 19))
}
