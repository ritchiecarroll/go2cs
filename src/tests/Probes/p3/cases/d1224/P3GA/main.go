package main

import (
	"fmt"

	"P3GA/lib"
)

type ListOptions struct{ Page int }

type Box[T any] struct{ Value T }

func (b *Box[T]) Set(v T) { b.Value = v }

func show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

func touch[T any](p *T) string { return fmt.Sprintf("%+v", *p) }

func deref[T any](p *T) T { return *p }

func id[T any](v T) T { return v }

func pair[A, B any](a A, b B) string { return fmt.Sprintf("%+v %+v", a, b) }

func all[T any](vs ...T) string { return fmt.Sprintf("%d %T", len(vs), vs) }

func send[T any](ch chan string, v T) { ch <- fmt.Sprintf("%+v", v) }

func wrap[T any](v T) string { return show(&struct{ V T }{v}) }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

var pkgv = show(&struct{ A int }{21})

func g1() { line(1, show(&struct{ A int }{1})) }

func g2() { line(2, touch(&struct{ A int }{2})) }

func g3() {
	v := deref(&struct {
		A int
		B string
	}{3, "x"})
	v.A++
	line(3, v, fmt.Sprintf("%T", v))
}

func g4() { line(4, pair(&struct{ A int }{4}, &struct{ B string }{"b"})) }

func g5() {
	a := show(&struct{ A int }{5})
	b := show(&struct{ A int }{6})
	x := &struct{ A int }{7}
	x.A++
	line(5, a, b, *x)
}

func g6() { line(6, wrap(6), wrap("six"), wrap(ListOptions{6})) }

func g7() { line(7, show(&[]struct{ A int }{{1}, {2}})) }

func g8() { line(8, show(&map[string]struct{ A int }{"k": {8}})) }

func g9() { line(9, show(&ListOptions{9})) }

func g10() {
	line(10, show(&struct {
		In struct{ X int }
		N  int
	}{struct{ X int }{1}, 10}))
}

func g11() { line(11, show[*struct{ A int }](&struct{ A int }{11})) }

func g12() {
	f := show[*struct{ A int }]
	line(12, f(&struct{ A int }{12}))
}

func g13() {
	b := Box[*struct{ A int }]{}
	b.Set(&struct{ A int }{13})
	b.Value.A++
	line(13, *b.Value)
}

func g14() { line(14, lib.Show(&struct{ A int }{14})) }

func g15() { line(15, all(&struct{ A int }{1}, &struct{ A int }{2})) }

func g16() {
	line(16, show(&struct {
		ListOptions
		A int `json:"a"`
	}{ListOptions{1}, 16}))
}

func g17() {
	p := &struct{ Next *ListOptions }{&ListOptions{17}}
	line(17, touch(&struct{ Next *ListOptions }{p.Next}) == touch(p), p.Next.Page)
}

func g18() {
	var keep *struct{ A int }
	keep = id(&struct{ A int }{18})
	keep.A++
	again, ok := any(keep).(*struct{ A int })
	line(18, keep.A, again == keep, ok)
}

func g19() {
	ch := make(chan string, 2)
	go send(ch, &struct{ A int }{19})
	first := <-ch
	func() {
		defer send(ch, &struct{ B int }{19})
	}()
	line(19, first, <-ch)
}

func g20() { line(20, show(id((&struct{ A int }{20})))) }

func g21() { line(21, pkgv) }

func g22() {
	type local struct{ A int }
	line(22, show(&local{22}), show(&struct{ local }{local{22}}))
}

func g23() { line(23, show(&Box[struct{ A int }]{struct{ A int }{23}})) }

func g24() { line(24, lib.Via(&struct{ A int }{24})) }

func g25() {
	late := func() string { return touch(&struct{ When string }{"now"}) }
	line(25, late(), touch(&struct{ When string }{"then"}))
}

func g26() {
	p := &struct{ A [2]int }{[2]int{1, 2}}
	q := id(p)
	q.A[0] = 26
	c := deref(&struct{ A [2]int }{[2]int{3, 4}})
	d := c
	d.A[0] = 9
	line(26, p.A, c.A, d.A)
}

func main() {
	g1()
	g2()
	g3()
	g4()
	g5()
	g6()
	g7()
	g8()
	g9()
	g10()
	g11()
	g12()
	g13()
	g14()
	g15()
	g16()
	g17()
	g18()
	g19()
	g20()
	g21()
	g22()
	g23()
	g24()
	g25()
	g26()
}
