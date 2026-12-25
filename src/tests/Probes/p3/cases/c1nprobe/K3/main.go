package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ v T }

func (t Tagged[T, PT]) Size() int { return 1 }

func (t *Tagged[T, PT]) Ptr() PT { return &t.v }

type Pair[X any] struct{ a, b X }

func id[X any](x X) X { return x }

func count[X any](xs ...X) int { return len(xs) }

func kind(v any) string {
	switch x := v.(type) {
	case Tagged[Label, *Label]:
		return "value " + x.v.L
	case *Tagged[Label, *Label]:
		return "pointer " + x.v.L
	}
	return "other"
}

func main() {
	tg := Tagged[Label, *Label]{v: Label{L: "k"}}

	// The written instantiation as a type argument, explicit and nested.
	c := id[Tagged[Label, *Label]](tg)
	p := Pair[Tagged[Label, *Label]]{a: tg, b: Tagged[Label, *Label]{v: Label{L: "b"}}}
	fmt.Println(c.v, p.a.v, p.b.v, count[Tagged[Label, *Label]](tg, c))

	// make, a channel, a func literal and a type switch.
	ms := make([]Tagged[Label, *Label], 2)
	ms[1].Ptr().Set("made")
	ch := make(chan Tagged[Label, *Label], 1)
	ch <- tg
	f := func(t Tagged[Label, *Label]) *Tagged[Label, *Label] { return &t }
	got := f(<-ch)
	got.Ptr().Set("lit")
	fmt.Println(ms[1].v, got.v, kind(tg), kind(got), kind(3))

	// A map keyed by the type, and an anonymous struct field of it.
	mk := map[Tagged[Label, *Label]]int{tg: 1}
	an := struct{ t Tagged[Label, *Label] }{t: tg}
	var pp **Tagged[Label, *Label]
	q := &tg
	pp = &q
	(*pp).Ptr().Set("deep")
	fmt.Println(mk[Tagged[Label, *Label]{v: Label{L: "k"}}], an.t.v, tg.v)
}
