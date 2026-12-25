package main

import (
	"fmt"

	"example.com/reach/lib"
)

type wrap struct{ lib.Pair }

// The name Pair on each of these is not the embedded interface's field.
type field struct {
	wrap
	Pair string
}

type method struct{ wrap }

func (method) Pair() string { return "method Pair" }

type a struct{ lib.Pair }

type b struct{ Pair }

type Pair interface{ Third() string }

type two struct {
	a
	b
}

type named struct {
	Pair int
	*lib.TApp
	k int
}

func (n *named) First() string { return "own First" }

// These reach it.
type plain struct{ wrap }

type partly struct{ wrap }

func (p *partly) First() string { return "partly First" }

type box struct{ lib.Box }

type gen[T any] struct {
	wrap
	v T
}

type below struct{ gen[int] }

func main() {
	f, m := field{wrap{lib.Impl{S: "f"}}, "field Pair"}, method{wrap{lib.Impl{S: "m"}}}
	t, n := two{a{lib.Impl{S: "t"}}, b{}}, &named{7, &lib.TApp{Pair: lib.Impl{S: "n"}}, 1}
	fmt.Println(f.Pair, f.wrap.First(), m.Pair(), m.wrap.Second(), t.a.First(), t.b.Pair == nil, n.Pair, n.First(), n.TApp.Second(), n.k)
	pa := &partly{wrap{lib.Impl{S: "pa"}}}
	for _, p := range []lib.Pair{plain{wrap{lib.Impl{S: "pl"}}}, pa, box{lib.NewBox("bx")}, gen[string]{wrap{lib.Impl{S: "g"}}, "v"}, below{gen[int]{wrap{lib.Impl{S: "be"}}, 1}}} {
		fmt.Println(p.First(), p.Second())
	}
	var x any = pa
	_, ok := x.(lib.Pair)
	fmt.Println(ok, pa.Second())
}
