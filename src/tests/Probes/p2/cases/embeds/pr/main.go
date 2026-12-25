package main

import (
	"fmt"

	"example.com/probe/embedded"
	"example.com/probe/trace"
)

type Span struct{ trace.Span }

type Outer struct{ Span }
type OuterPointer struct{ *Span }

type plain struct{}

func (plain) span() string { return "plain" }

type below struct{ plain }
type below2 struct{ below }
type below3 struct{ below2 }

type AsDeep struct {
	Outer
	below2
}
type Deeper struct {
	Outer
	below3
}
type BesidePointer struct {
	*Outer
	below2
}
type BesidePointers struct {
	OuterPointer
	*below3
}
type OverAsDeep struct{ AsDeep }

type field struct {
	Outer
	span int
}
type overField struct{ field }

type spanner interface{ span() string }

func both(name string, value any) {
	own := "no"

	if s, ok := value.(spanner); ok {
		own = s.span()
	}

	fmt.Printf("%s: %s | %s\n", name, own, embedded.Read(value))
}

func main() {
	s := Span{trace.New("t")}
	o := Outer{s}
	b2 := below2{below{}}
	b3 := below3{b2}
	fmt.Println(AsDeep{o, b2}.span(), Deeper{o, b3}.span(), BesidePointer{&o, b2}.span(), BesidePointers{OuterPointer{&s}, &b3}.span())
	fmt.Println(OverAsDeep{AsDeep{o, b2}}.span())
	both("AsDeep", AsDeep{o, b2})
	both("*AsDeep", &AsDeep{o, b2})
	both("Deeper", Deeper{o, b3})
	both("BesidePointer", BesidePointer{&o, b2})
	both("BesidePointers", BesidePointers{OuterPointer{&s}, &b3})
	both("OverAsDeep", OverAsDeep{AsDeep{o, b2}})
	both("field", field{o, 1})
	over := overField{field{o, 3}}
	over.span++
	fmt.Println(over.span, over.field.span, overField{field{o, 5}}.span)
}
