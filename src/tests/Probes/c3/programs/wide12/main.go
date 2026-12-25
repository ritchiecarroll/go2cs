package main

import "fmt"

type hold[E any] struct{ V E }
type other[E any] struct{ V E }

func (h hold[E]) Get() E       { return h.V }
func (h hold[E]) Name() string { return "hold" }

type plain struct{ V int }

func (h plain) Get() int     { return h.V }
func (h plain) Name() string { return "plain" }

type valued[E any] interface {
	~struct{ V E }
	Get() E
}
type named interface {
	~struct{ V int }
	Get() int
	Name() string
}

func show[E any, H valued[E]](h H) string { return fmt.Sprintf("%T %v", h, h) }
func viaNamed[H named](h H) string        { return show[int](h) }
func nameOf[H named](h H) string          { return h.Name() + show[int](h) }

// inLit returns *p, which a change to the converted value does not reach.
func inLit[E any, H ~struct{ V E }](p *H, set func(*E, int)) H {
	x := struct{ V E }(*p)
	set(&x.V, 10)
	return *p
}
func toHold[E any, H ~struct{ V E }](p *H) hold[E] { return hold[E](*p) }
func toH[E any, H ~struct{ V E }](p *hold[E]) H    { return H(*p) }
func litH[E any, H ~struct{ V E }](p *E) H         { return H{V: *p} }
func toOther[E any](p *hold[E]) other[E]           { return other[E](*p) }
func back[E any](p *other[E]) (h hold[E])          { h = hold[E](*p); return }
func hh[E any, H, G ~struct{ V E }](p *G) H        { return H(*p) }

type S struct{ A [2]int }

func check[E any](set func(*E, int), h hold[E]) {
	a, b, c, d := inLit(&h, set), toHold[E](&h), toH[E, other[E]](&h), litH[E, hold[E]](&h.V)
	e := toOther(&h)
	f := back(&e)
	g := hh[E, other[E]](&h)
	set(&b.V, 11)
	set(&c.V, 12)
	set(&d.V, 13)
	set(&e.V, 14)
	set(&f.V, 15)
	set(&g.V, 16)
	fmt.Println(a, b, c, d, e, f, g, h)
}

func main() {
	check(func(p *[2]int, n int) { p[0] = n }, hold[[2]int]{[2]int{1, 2}})
	check(func(p *S, n int) { p.A[1] = n }, hold[S]{S{[2]int{1, 2}}})
	check(func(p *int, n int) { *p = n }, hold[int]{1})
	check(func(p *[]int, n int) { (*p)[0] = n }, hold[[]int]{[]int{1, 2}})
	fmt.Println(viaNamed(plain{3}), nameOf(plain{4}))
}
