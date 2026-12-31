package main

import (
	"errors"
	"fmt"

	"PredeclaredTypeNames/lib"
)

type overLib struct{ lib.Holder }

func second[T any](a, b T) T { return b }

// The same names in another package: its types reach this one through results and fields.
func foreign() {
	e := lib.New(3)
	s := lib.Text([]uint8("text"))
	es, m, p := lib.Many()
	g := lib.Gen()
	fmt.Println(e.Fail(), len(s), len(es), len(m[1]), p.N, p.Name(), g.Get(), g.V, lib.Byte().N)
	fmt.Printf("%T %T %T %T %T %T %T\n", e, s, es, m, p, g, lib.Zero)
	h := lib.Holder{E: e, S: s}
	o := overLib{h}
	o.N = 8
	fmt.Println(h.E.Fail(), len(o.S), o.N, o.Name(), len(o.F.V))
	std := errors.New("std")
	fmt.Println(std, second(s, m[1])[0], second(e, es[0]).Fail(), second(*p, lib.Byte()).N)
	xs := append(es, e, lib.Bad{})
	f := func() func() int { return xs[1].Fail }()
	fmt.Println(len(xs), f(), lib.Zero == nil)
	arr := [2]struct{ x any }{{s}, {e}}
	_, isErr := arr[1].x.(interface{ Fail() int })
	_, isStd := arr[1].x.(error)
	fmt.Println(isErr, isStd)
	e9, s9, g9, by := lib.New(9), lib.Text(nil), lib.Gen(), lib.Byte()
	pe, ps, pg, pb := &e9, &s9, &g9, &by
	*pe, *ps, pg.V, pb.N = e, s, 77, 78
	fmt.Println(e9.Fail(), len(s9), g9.Get(), by.N, second(pe, pe) == pe)
	defer func() { fmt.Println(s9[0], by.Name()) }()
	mm := func() any { es, m, _ := lib.Many(); clear(m); return append(es, es...) }
	fmt.Printf("%T\n", mm())
	r := lib.Do(always(e, s))
	fmt.Println(r.Fail())
	ch := make(chan any, 1)
	ch <- *p
	fmt.Println(<-ch == any(lib.Byte()))
}

func always[E, S any](e E, _ S) func(S) E { return func(S) E { return e } }
