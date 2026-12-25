package main

import (
	"fmt"
	"reflect"

	"q6/lib"
)

type Decoder interface{ Decode() string }

type C struct{}

func (C) Decode() string { return "C" }

type P struct{ n int }

func (p *P) Decode() string { p.n++; return "P" }

type impl struct{}

func (impl) Decode() string { return "impl" }

type Tie struct {
	C
	Decoder
}

type TiePtr struct {
	P
	Decoder
}

type Two struct {
	Decoder
	fmt.Stringer
	E1
}
type E1 struct{ Decoder }

type Mid struct{ C }

// The interface's is one down, C's two.
type Near struct {
	Mid
	Decoder
}

// C's is one down, the interface's two.
type Far struct {
	C
	E1
}

type Str struct{}

func (Str) String() string { return "str" }

// Printing Tie2 uses neither String.
type Tie2 struct {
	Str
	fmt.Stringer
}

type Deep struct{ Tie }

func show(name string, v any) {
	d, ok := v.(Decoder)
	t := reflect.TypeOf(v)
	_, has := t.MethodByName("Decode")
	fmt.Print(name, " ", ok, " ", t.NumMethod(), " ", has)
	switch v.(type) {
	case interface{ Decode() string }:
		fmt.Print(" case")
	}
	if ok {
		fmt.Print(" ", d.Decode(), " ", reflect.ValueOf(v).MethodByName("Decode").Call(nil)[0], " ", reflect.ValueOf(v).Method(0).Call(nil)[0])
	}
	fmt.Println()
}

func main() {
	show("Tie", Tie{Decoder: impl{}})
	show("&Tie", &Tie{Decoder: impl{}})
	show("TiePtr", TiePtr{Decoder: impl{}})
	show("&TiePtr", &TiePtr{Decoder: impl{}})
	show("Two", Two{E1: E1{impl{}}, Decoder: C{}})
	show("Near", Near{Decoder: impl{}})
	show("&Near", &Near{Decoder: impl{}})
	show("Far", Far{E1: E1{impl{}}})
	show("&Far", &Far{E1: E1{impl{}}})
	show("Deep", Deep{Tie{Decoder: impl{}}})
	show("lib.Tie", lib.Tie{Decoder: lib.Impl{}})
	show("&lib.Tie", &lib.Tie{Decoder: lib.Impl{}})
	show("lib.Near", lib.Near{Decoder: lib.Impl{}})
	show("&lib.Near", &lib.Near{Decoder: lib.Impl{}})
	fmt.Println(Tie2{Stringer: nil})
	n := Near{Decoder: impl{}}
	fmt.Println(n.Decode(), Near.Decode(n))
}
