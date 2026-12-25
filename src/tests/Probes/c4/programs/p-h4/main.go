package main

import "fmt"

type P struct {
	tok int
	lit string
	a   []int
}

func (p *P) next() int   { p.tok++; return p.tok }
func (p *P) str() string { p.lit += "x"; return p.lit }

var g int

func incG() int { g++; return g }

func main() {
	x := 0
	inc := func() int { x++; return x }
	x, y := inc(), inc()
	fmt.Println("redecl", x, y)
	x, z := inc(), 1
	fmt.Println("redecl one call", x, z)
	x, y = inc(), inc()
	fmt.Println("assign", x, y)
	y, x = inc(), inc()
	fmt.Println("assign rev", x, y)
	x, w := y, x
	fmt.Println("swap redecl", x, w)
	x, v := x+1, inc()
	fmt.Println("read+call", x > 0, v)
	g, k := incG(), incG()
	fmt.Println("global shadow", g, k)
	p := &P{a: []int{0, 0, 0, 0, 0, 0, 0, 0}}
	p.tok, p.lit = p.next(), p.str()
	fmt.Println("field", p.tok, p.lit)
	p.tok, y = p.next(), p.next()
	fmt.Println("field2", p.tok, y)
	a, b := 1, 2
	set := func() int { a, b = 10, 20; return 5 }
	a, c := b, set()
	fmt.Println("captured", a, b, c)
	a, b = set(), a
	fmt.Println("captured2", b)
	n, err := 0, error(nil)
	rd := func() (int, error) { n += 100; return 3, nil }
	n, err = rd()
	fmt.Println("multi", n, err)
	n, m := rd()
	fmt.Println("multi redecl", n, m)
	n += func() int { n = 50; return 1 }()
	i := 0
	nx := func() int { i++; return i }
	i = nx() + nx()
	fmt.Println("single", i)
	var q, r int
	q, r, i = nx(), nx(), nx()
	fmt.Println("three", q, r, i)
	i, j, l := nx(), nx(), nx()
	fmt.Println("three redecl", i, j, l)
}
