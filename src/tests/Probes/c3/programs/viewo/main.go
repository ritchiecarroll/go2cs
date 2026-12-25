package main

import "fmt"

type gen[E any] struct {
	V E
	N int
}

func (g *gen[E]) set(o gen[E])                   { *g = o }
func (g *gen[E]) put(v E)                        { g.V = v }
func (g *gen[E]) swap(o *gen[E])                 { *g, *o = *o, *g }
func assign[E any](p *gen[E], o gen[E])          { *p = o }
func assignE[E any](p *E, o E)                   { *p = o }
func fill[E any](s []E, v E)                     { s[0] = v }
func local[E any](x, y gen[E], see func(*E)) int { see(&x.V); x = y; return x.N }
func localE[E any](x, y E, see func(*E)) E       { see(&x); x = y; return x }
func mapv[E any](m map[int]*gen[E], o gen[E])    { *m[1] = o }

func mk() (*gen[[2]int], []int) { g := &gen[[2]int]{[2]int{1, 2}, 1}; return g, g.V[:] }

func main() {
	y := gen[[2]int]{[2]int{8, 9}, 2}
	g, s := mk()
	g.set(y)
	fmt.Println("set", s, g.V[0])
	g, s = mk()
	g.put(y.V)
	fmt.Println("put", s, g.V[0])
	g, s = mk()
	h, t := mk()
	h.V[0] = 5
	g.swap(h)
	fmt.Println("swap", s, t, g.V[0], h.V[0])
	g, s = mk()
	assign(g, y)
	fmt.Println("assign", s, g.V[0], y.V[0])
	g, s = mk()
	assignE(&g.V, y.V)
	fmt.Println("assignE", s, g.V[0], y.V[0])
	e := [][2]int{{1, 2}, {3, 4}}
	e0 := e[0][:]
	fill(e, [2]int{5, 6})
	fmt.Println("fill", e0, e)
	var seen []int
	see := func(p *[2]int) { seen = p[:] }
	fmt.Println(local(gen[[2]int]{[2]int{1, 2}, 1}, y, see))
	fmt.Println("local", seen)
	w := localE([2]int{1, 2}, y.V, see)
	fmt.Println("localE", seen, w)
	g, s = mk()
	mapv(map[int]*gen[[2]int]{1: g}, y)
	fmt.Println("mapv", s, g.V[0])
}
