// A wrapper named like the interface it embeds, whose hidden method a third package declares; beside it, methods and
// fields of main with that method's name, at several depths.
package main

import (
	"fmt"

	"P50E/inner"
	"P50E/lib"
)

type spanner interface{ span() string }

type below struct{ n string }

func (b below) span() string { return b.n + ".main-span" }

type below2 struct{ n string }

func (b below2) span() string { return b.n + ".main2-span" }

type Span struct{ lib.Span }
type Outer struct{ Span }
type OuterPtr struct{ *Span }

// 1: main's own three embeds down, the hidden one three
type d2 struct{ below }
type d1 struct{ d2 }
type deepOwn struct {
	Outer
	d1
}

// 2: main's own one embed down, the hidden one four
type wrapOuter struct{ Outer }
type deepLib struct {
	wrapOuter
	below
}

// 3: two of main's own at one depth
type amb struct {
	Outer
	below
	below2
}

// 4: a generic struct
type gen[T any] struct {
	Outer
	below
	t T
}

// 5: a field of the name one embed down, and on the struct
type fld struct{ span string }
type withField struct {
	Outer
	fld
}
type ownField struct {
	OuterPtr
	span string
}

// 6: main's own interface beside it
type mainOuter struct{ spanner }
type twoIfaces struct {
	Outer
	mainOuter
}

// 7: a method of the struct's own, by value and by pointer
type ownMethod struct{ Outer }

func (ownMethod) span() string { return "own-method" }

type ownPtrMethod struct{ OuterPtr }

func (*ownPtrMethod) span() string { return "own-ptr-method" }

// 8: types defined over these, and a struct over them
type definedDeep deepOwn
type definedOwn ownMethod
type over struct{ *deepOwn }
type overDefined struct{ definedDeep }

func askMain(v any) string {
	if s, ok := v.(spanner); ok {
		return s.span()
	}
	return "no"
}

func ask(v any) string { return inner.Read(v) + " " + lib.Ask(v) + " " + askMain(v) }

func main() {
	s := Span{lib.New("a")}
	o, op := Outer{s}, OuterPtr{&s}
	b := below{"b"}
	v1 := deepOwn{o, d1{d2{b}}}
	fmt.Println(1, ask(v1), "|", ask(&v1), "|", v1.span(), v1.Name())
	v2 := deepLib{wrapOuter{o}, b}
	fmt.Println(2, ask(v2), "|", ask(&v2), "|", v2.span(), v2.Name())
	v3 := amb{o, b, below2{"e"}}
	fmt.Println(3, ask(v3), "|", ask(&v3), "|", v3.Name())
	v4 := gen[int]{o, b, 7}
	fmt.Println(4, ask(v4), "|", ask(&v4), "|", v4.span(), v4.t)
	v5, v5b := withField{o, fld{"field"}}, ownField{op, "own-field"}
	fmt.Println(5, ask(v5), "|", ask(&v5), "|", v5.span, "|", ask(v5b), "|", ask(&v5b), "|", v5b.span)
	v6 := twoIfaces{o, mainOuter{b}}
	fmt.Println(6, ask(v6), "|", ask(&v6), "|", v6.span())
	v7, v7b := ownMethod{o}, ownPtrMethod{op}
	fmt.Println(7, ask(v7), "|", ask(&v7), "|", ask(v7b), "|", ask(&v7b), "|", v7.span(), v7b.span())
	v8, v8b, v8c, v8d := definedDeep(v1), definedOwn(v7), over{&v1}, overDefined{definedDeep(v1)}
	fmt.Println(8, ask(v8), "|", ask(&v8), "|", ask(v8b), "|", ask(&v8b), "|", ask(v8c), "|", ask(&v8c), "|", ask(v8d), "|", ask(&v8d))
	fmt.Println(9, ask(o), "|", ask(&o), "|", ask(op), "|", ask(&op), "|", ask(s), "|", ask(&s))
}
