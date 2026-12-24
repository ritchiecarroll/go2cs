package main

import (
	"fmt"

	"SameNameWrapperHiddenMethod/embedded"
	"SameNameWrapperHiddenMethod/trace"
	"SameNameWrapperHiddenMethod/wrap"
)

// Methods and fields of this package that have the hidden method's bare name: Go tells them apart from it.
type plain struct{}

func (plain) span() string { return "plain" }

type plainPointer struct{}

func (*plainPointer) span() string { return "plain pointer" }

type below struct{ plain }
type below2 struct{ below }
type below3 struct{ below2 }

type Shallower struct {
	Outer
	below
}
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
type BesideForeign struct {
	Foreign
	below3
}
type BesideDefined struct {
	defined
	Span below2
	below3
}
type PointerMethod struct {
	Outer
	plainPointer
}
type OverAsDeep struct{ AsDeep }
type Nearer struct {
	Shallower
	trace.Span
}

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

func names() {
	s := Span{trace.New("t")}
	o := Outer{s}
	f := Foreign{wrap.Span{Span: s.Span}}
	b := below{}
	b2 := below2{b}
	b3 := below3{b2}

	pointerMethod := PointerMethod{o, plainPointer{}}

	fmt.Println(Shallower{o, b}.span(), AsDeep{o, b2}.span(), Deeper{o, b3}.span(), BesidePointer{&o, b2}.span(), BesidePointers{OuterPointer{&s}, &b3}.span())
	fmt.Println(BesideForeign{f, b3}.span(), BesideDefined{defined{s.Span}, b2, b3}.span(), pointerMethod.span(), OverAsDeep{AsDeep{o, b2}}.span())

	both("Shallower", Shallower{o, b})
	both("*Shallower", &Shallower{o, b})
	both("AsDeep", AsDeep{o, b2})
	both("*AsDeep", &AsDeep{o, b2})
	both("Deeper", Deeper{o, b3})
	both("*Deeper", &Deeper{o, b3})
	both("BesidePointer", BesidePointer{&o, b2})
	both("BesidePointers", BesidePointers{OuterPointer{&s}, &b3})
	both("*BesidePointers", &BesidePointers{OuterPointer{&s}, &b3})
	both("BesideForeign", BesideForeign{f, b3})
	both("*BesideForeign", &BesideForeign{f, b3})
	both("BesideDefined", BesideDefined{defined{s.Span}, b2, b3})
	both("PointerMethod", pointerMethod)
	both("*PointerMethod", &pointerMethod)
	both("OverAsDeep", OverAsDeep{AsDeep{o, b2}})
	both("*OverAsDeep", &OverAsDeep{AsDeep{o, b2}})
	both("Nearer", Nearer{Shallower{o, b}, trace.New("near")})
	both("*Nearer", &Nearer{Shallower{o, b}, trace.New("near")})
	both("field", field{o, 1})
	both("*overField", &overField{field{o, 1}})

	over := overField{field{o, 3}}
	over.span++
	fmt.Println(over.span, over.field.span, overField{field{o, 5}}.span)
}
