// A method or a field of main's own beside another package's hidden method of the same name.
package main

import (
	"fmt"

	"P50A/lib"
	"P50A/mid"
)

type spanner interface{ span() string }

type below struct{ n string }

func (b below) span() string { return b.n + ".main-span" }

type Outer struct{ lib.Spanner }

// 1: both names below, of two packages
type both struct {
	Outer
	below
}
type bothPtr struct {
	*Outer
	*below
}

// 2: the type's own method
type ownMethod struct{ Outer }

func (o ownMethod) span() string { return "own-method" }

// 3: a field of the name
type ownField struct {
	Outer
	span string
}

// 4: types defined over them
type defined both
type definedOwn ownMethod

// 5: through another package's structs, one and two levels
type viaMid struct{ *mid.OpenBox }
type viaMidSpan struct {
	mid.PtrBox
	below
}

// 6: a generic interface below
type tagBox struct{ lib.Tag[int] }
type tagged struct {
	tagBox
	below
}

func askMain(v any) string {
	if s, ok := v.(spanner); ok {
		return s.span()
	}
	return "no"
}

func which(v any) string {
	switch s := v.(type) {
	case spanner:
		return "main:" + s.span()
	case lib.Spanner:
		return "lib"
	}
	return "neither"
}

func ask(v any) string { return lib.AskSpan(v) + " " + askMain(v) + " " + which(v) }

func main() {
	a := lib.New("a")
	o := Outer{a}
	b := below{"b"}
	v1, v2 := both{o, b}, bothPtr{&o, &b}
	fmt.Println(1, ask(v1), "|", ask(&v1), "|", ask(v2), "|", ask(&v2), "|", v1.span(), v2.span())
	v3 := ownMethod{o}
	fmt.Println(2, ask(v3), "|", ask(&v3), "|", v3.span())
	v4 := ownField{o, "field"}
	fmt.Println(3, ask(v4), "|", ask(&v4), "|", v4.span)
	v5, v6 := defined(v1), definedOwn(v3)
	fmt.Println(4, ask(v5), "|", ask(&v5), "|", ask(v6), "|", ask(&v6), "|", v5.span())
	v7 := viaMid{&mid.OpenBox{Sealed: lib.New("s")}}
	v8 := viaMidSpan{mid.PtrBox{SpanBox: &mid.SpanBox{Spanner: lib.New("m")}}, b}
	fmt.Println(5, lib.AskSealed(v7), "|", lib.AskSealed(&v7), "|", ask(v8), "|", ask(&v8), "|", v8.span())
	v9 := tagged{tagBox{lib.IntTag{V: 7}}, b}
	fmt.Println(6, lib.AskTagInt(v9), lib.AskTagString(v9), lib.AskTagInt(&v9), lib.AskTagString(&v9), askMain(v9))
	fmt.Println(7, ask(o), "|", ask(&o), "|", ask(b), "|", ask(&b), "|", ask(a), "|", ask(7))
}
