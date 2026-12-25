// Depths and rivals beside another package's hidden method of the same name.
package main

import (
	"fmt"

	"P50D/lib"
	"P50D/lib2"
)

type spanner interface{ span() string }

type below struct{ n string }

func (b below) span() string { return b.n + ".main-span" }

type below2 struct{ n string }

func (b below2) span() string { return b.n + ".main2-span" }

type Outer struct{ lib.Spanner }
type Outer2 struct{ lib2.Spanner }

// 1: the hidden methods of two other packages
type two struct {
	Outer
	Outer2
}

// 2: main's own three embeds down, lib's two
type d2 struct{ below }
type d1 struct{ d2 }
type deepOwn struct {
	Outer
	d1
}

// 3: main's own one embed down, lib's three
type wrapOuter struct{ Outer }
type deepLib struct {
	wrapOuter
	below
}

// 4: two of main's own at one depth
type amb struct {
	Outer
	below
	below2
}

// 5: a generic struct
type gen[T any] struct {
	Outer
	below
	t T
}

// 6: a field of the name one embed down
type fld struct{ span string }
type withField struct {
	Outer
	fld
}

// 7: main's own interface beside lib's
type mainOuter struct{ spanner }
type twoIfaces struct {
	Outer
	mainOuter
}

// 8: all three
type three struct {
	Outer
	Outer2
	below
}

func askMain(v any) string {
	if s, ok := v.(spanner); ok {
		return s.span()
	}
	return "no"
}

func ask(v any) string { return lib.AskSpan(v) + " " + lib2.AskSpan(v) + " " + askMain(v) }

func main() {
	o, o2 := Outer{lib.Real{N: "a"}}, Outer2{lib2.Real{N: "c"}}
	b := below{"b"}
	v1 := two{o, o2}
	fmt.Println(1, ask(v1), "|", ask(&v1))
	v2 := deepOwn{o, d1{d2{b}}}
	fmt.Println(2, ask(v2), "|", ask(&v2), "|", v2.span())
	v3 := deepLib{wrapOuter{o}, b}
	fmt.Println(3, ask(v3), "|", ask(&v3), "|", v3.span())
	v4 := amb{o, b, below2{"e"}}
	fmt.Println(4, ask(v4), "|", ask(&v4))
	v5 := gen[int]{o, b, 7}
	fmt.Println(5, ask(v5), "|", ask(&v5), "|", v5.span(), v5.t)
	v6 := withField{o, fld{"field"}}
	fmt.Println(6, ask(v6), "|", ask(&v6), "|", v6.span)
	v7 := twoIfaces{o, mainOuter{b}}
	fmt.Println(7, ask(v7), "|", ask(&v7), "|", v7.span())
	v8 := three{o, o2, b}
	fmt.Println(8, ask(v8), "|", ask(&v8), "|", v8.span())
}
