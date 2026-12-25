package main

import (
	"fmt"

	"P36A/lib"
)

type shower interface{ Show() string }

type setter[T any] interface {
	*T
	Set(string)
}

type both[T any] interface {
	*T
	Set(string)
	Show() string
}

type box[T shower] struct{ v T }

func (b *box[T]) get() string { return b.v.Show() }

type hold[T any, PT both[T]] struct{ p PT }

func (h hold[T, PT]) run(s string) string { h.p.Set(s); return h.p.Show() }

func parse[T any, PT setter[T]](s string) T {
	var t T
	PT(&t).Set(s)
	return t
}

func fill[T any, PT setter[T]](p PT, s string) T {
	p.Set(s)
	return *p
}

func each[T shower](xs ...T) string {
	out := ""
	for _, x := range xs {
		out += x.Show() + ";"
	}
	return out
}

func pick[K comparable, T shower](m map[K]T, k K) string { return m[k].Show() }

type G = lib.Gauge

func main() {
	// 1: the alias's target, by its name, by a second alias and by inference
	g := parse[lib.Gauge]("42")
	g2 := parse[G]("43")
	b, p := &box[G]{g2}, &box[*G]{&g2}
	h := hold[lib.Gauge, *lib.Gauge]{&g}
	f := each[lib.Gauge]
	s1, s2, s3 := each(g, g2), b.get(), p.get()
	s4 := h.run("8")
	s5 := f(g)
	s6 := fill(&g2, "9").Show()
	fmt.Println(1, s1, s2, s3, s4, s5, s6, p.get())

	// 2: behind a pointer
	m := lib.NewMeter(3)
	m2 := fill(m, "4")
	fmt.Println(2, each(m), each(*m), each(m2), (&box[lib.MeterPtr]{m}).get())

	// 3: a slice element and an array element
	ds := lib.NewDials(2)
	d := fill(&ds[1], "abc")
	ks := lib.NewKnobs()
	k := fill(&ks[0], "7")
	fmt.Println(3, each(ds...), each(ds[0], d), each(ks[0], ks[1], k), each(&ds[0], &ds[1]))

	// 4: a map's key and its pointer value
	bd := lib.NewBoard()
	for key, l := range bd {
		fill(l, "on")
		fmt.Println(4, pick(bd, key), each(key), each(l), each(*l))
	}

	// 5: a channel's element
	w := lib.NewWires()
	x, y := <-w, <-w
	fmt.Println(5, each(x, y))

	// 6: a type argument at depth two
	cc := lib.NewCoreCell(5)
	fill(cc.V.V, "6")
	fmt.Println(6, each(cc), each(cc.V), each(cc.V.V), (&box[lib.CoreCell]{cc}).get())
}
