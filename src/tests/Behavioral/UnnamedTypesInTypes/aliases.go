package main

import (
	"fmt"

	"go2cs/UnnamedTypesInTypes/lib"
)

type BS = Box[struct{ X int }]

type FN map[string]func(int) struct{ Y int }

type FM map[string]func(struct{ P int }, struct{ Q int }) (struct{ Y int }, error)

type FC chan func() []struct{ C int }

func gen[T any](t T) (int, T) {
	type L map[string]struct{ V T }
	l := L{"a": {V: t}}
	l["b"] = struct{ V T }{t}
	x := l["a"]
	x.V = l["b"].V
	return len(l), x.V
}

func genS[T any](t T) int {
	type L map[struct{ K string }]struct{ V T }
	l := L{{"a"}: {V: t}}
	fmt.Println(l)
	return len(l)
}

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func gv[T any](b box[T]) T { return interface{ Get() T }(b).Get() }

func gp[T any](b *box[T]) T {
	i := interface{ Get() T }(b)
	b.v = i.Get()
	return i.Get()
}

func gm[T any](m map[string]T) any { return interface{ Get() T }(box[T]{m["a"]}) }

func aliases() {
	var b BS
	b.V.X = 1
	fmt.Println(b.V.X, b)
	c := BS{struct{ X int }{4}}
	fmt.Println(c == b, c)
	r := lib.Make(3)
	var q lib.Row = r
	q.V.X++
	fmt.Println(q, r, lib.Rows{{"k"}: q})
	f := FN{"a": func(i int) struct{ Y int } { return struct{ Y int }{i} }}
	fmt.Println(f["a"](3).Y)
	g := lib.Funcs{"a": func(i int) struct{ Y int } { return struct{ Y int }{i} }}
	fmt.Println(g["a"](5).Y)
	h := FM{"z": func(a struct{ P int }, b struct{ Q int }) (struct{ Y int }, error) {
		return struct{ Y int }{a.P + b.Q}, nil
	}}
	y, err := h["z"](struct{ P int }{1}, struct{ Q int }{2})
	fmt.Println(y, err)
	ch := make(FC, 1)
	ch <- func() []struct{ C int } { return []struct{ C int }{{6}} }
	fmt.Println((<-ch)()[0].C)
	fmt.Println(gen(1))
	fmt.Println(gen("s"))
	fmt.Println(genS(2.5))
	fmt.Println(gv(box[int]{4}), gp(&box[string]{"p"}), gm(map[string]int{"a": 1}))
}

type getter[T any] interface{ Get() T }

func gq[T any](b *box[T]) T {
	i := getter[T](b)
	return i.Get()
}

func gr[T any](b *box[T]) T {
	var i interface{ Get() T } = b
	return i.Get()
}

func getters() { fmt.Println(gq(&box[int]{1}), gr(&box[int]{2})) }

func (b *box[T]) Set(v T) { b.v = v }

func ng(b *box[int]) int {
	i := interface{ Set(int) }(b)
	b.v = 4
	i.Set(b.v + 1)
	return b.v
}

func setters() {
	b := box[int]{1}
	p := &b
	i := interface{ Get() int }(p)
	p.v = 8
	fmt.Println(ng(&box[int]{1}), i.Get(), interface{ Set(int) }(p) != nil)
}
