package main

import "fmt"

type gen[E any] struct {
	V E
	N int
}

func (g *gen[E]) set(o gen[E])          { *g = o }
func (g *gen[E]) put(v E)               { g.V = v }
func (g *gen[E]) swap(o *gen[E])        { *g, *o = *o, *g }
func (g *gen[E]) reset()                { var z gen[E]; *g = z }
func assign[E any](p *gen[E], o gen[E]) { *p = o }
func assignE[E any](p *E, o E)          { *p = o }
func swapE[E any](p, q *E)              { *p, *q = *q, *p }
func fill[E any](s []E, v E) {
	for i := range s {
		s[i] = v
	}
}
func fillG[E any](s []gen[E], v gen[E]) {
	for i := range s {
		s[i] = v
	}
}
func swapS[E any](s []gen[E])                       { s[0], s[1] = s[1], s[0] }
func arr[E any](p *[2]gen[E], o [2]gen[E])          { *p = o }
func cp[E any](d, s []gen[E])                       { copy(d, s) }
func local[E any](x, y gen[E], see func(*E)) gen[E] { see(&x.V); x = y; return x }
func localE[E any](x, y E, see func(*E)) E          { see(&x); x = y; return x }
func mapv[E any](m map[int]*gen[E], o gen[E])       { *m[1] = o }

type S struct{ A [2]int }

func main() {
	y := gen[[2]int]{[2]int{8, 9}, 2}
	n := func() (*gen[[2]int], []int) { g := &gen[[2]int]{[2]int{1, 2}, 1}; return g, g.V[:] }
	g, s := n()
	g.set(y)
	fmt.Println("set", s, *g)
	g, s = n()
	g.put(y.V)
	fmt.Println("put", s, *g)
	g, s = n()
	h, t := n()
	h.V[0] = 5
	g.swap(h)
	fmt.Println("swap", s, t, *g, *h)
	g, s = n()
	assign(g, y)
	s[0] = 7
	fmt.Println("assign", s, *g, y)
	g, s = n()
	p := &g.V[1]
	assignE(&g.V, y.V)
	*p = 6
	fmt.Println("assignE", s, *g, y)
	a, b := [2]int{1, 2}, [2]int{3, 4}
	as, bs := a[:], b[:]
	swapE(&a, &b)
	fmt.Println("swapE", as, bs, a, b)
	l := []gen[[2]int]{{V: [2]int{1, 2}}, {V: [2]int{3, 4}}}
	l0, l1 := l[0].V[:], &l[1].V[0]
	swapS(l)
	fmt.Println("swapS", l0, *l1, l)
	fillG(l, y)
	fmt.Println("fillG", l0, *l1, l)
	cp(l, []gen[[2]int]{{V: [2]int{11, 12}}})
	fmt.Println("copy", l0, *l1, l)
	e := [][2]int{{1, 2}, {3, 4}}
	e0 := e[0][:]
	fill(e, [2]int{5, 6})
	fmt.Println("fill", e0, e)
	r := [2]gen[[2]int]{}
	r = [2]gen[[2]int]{{V: [2]int{1, 2}}, {V: [2]int{3, 4}}}
	r0 := r[0].V[:]
	arr(&r, [2]gen[[2]int]{y, y})
	fmt.Println("arr", r0, r)
	var seen []int
	see := func(p *[2]int) { seen = p[:] }
	z := local(gen[[2]int]{[2]int{1, 2}, 1}, y, see)
	fmt.Println("local", seen, z)
	w := localE([2]int{1, 2}, y.V, see)
	fmt.Println("localE", seen, w)
	g, s = n()
	mapv(map[int]*gen[[2]int]{1: g}, y)
	fmt.Println("mapv", s, *g)
	q := &gen[S]{S{[2]int{1, 2}}, 1}
	qs := q.V.A[:]
	q.set(gen[S]{S{[2]int{8, 9}}, 1})
	fmt.Println("S set", qs, *q)
	q.put(S{[2]int{3, 4}})
	fmt.Println("S put", qs, *q)
}
