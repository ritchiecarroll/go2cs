package main

import (
	"fmt"
	"reflect"

	"ForeignInterfaceFieldPromotion/lib"
)

// A struct has a method that Go promotes from another package, but the struct did not say so in C#: a call was right, and an
// assertion, a type switch, fmt and reflect missed the method, with no error. Three causes:
//
//   - The method comes from an interface that lib does not export (hidden, and text for fmt).
//   - It comes from a struct (lib.V), beside another package's struct that has a deeper one from an interface (lib.Far).
//   - Its receiver is a pointer that lib's struct embeds, which puts it in the value method set (byPointer).

type said string

func (s said) Decode() string { return "said " + string(s) }
func (s said) String() string { return "text " + string(s) }

type hidden struct{ lib.Hidden }
type hiddenOuter struct{ lib.Outer }
type hiddenPointer struct{ *lib.Hidden }
type hiddenToPointer struct{ lib.ToHidden }
type overHidden struct{ hidden }
type overHiddenPointer struct{ *hidden }
type text struct{ lib.Text }
type generic[T any] struct {
	lib.Hidden
	v T
}

type mine struct{ lib.V }
type beside struct {
	lib.Far
	mine
}
type besidePointer struct {
	lib.Far
	*mine
}
type overBeside struct{ beside }

type byPointer struct{ lib.ByPointer }
type byPointer2 struct{ lib.ByPointer2 }
type byValue struct{ lib.ByValue }

// shadowed declares the method itself, and tied has two at one depth, so none.
type shadowed struct{ lib.Hidden }

func (shadowed) Decode() string { return "shadowed's" }

type tied struct {
	lib.Hidden
	lib.Near
}

type decode interface{ Decode() string }

func ask(name string, values ...any) {
	for _, v := range values {
		fmt.Printf("%s %d", name, reflect.TypeOf(v).NumMethod())
		if d, ok := v.(lib.Decoder); ok {
			fmt.Print(" lib.Decoder ", d.Decode())
		}
		if d, ok := v.(decode); ok {
			fmt.Print(", decode ", d.Decode())
		}
		switch d := v.(type) {
		case interface{ Decode() string }:
			fmt.Print(", literal ", d.Decode())
		case lib.Writer:
			fmt.Print(" lib.Writer ", d.Write())
		}
		if m := reflect.ValueOf(v).MethodByName("Decode"); m.IsValid() {
			fmt.Print(", reflect ", m.Call(nil)[0])
		}
		fmt.Println()
	}
}

func missed() {
	h := lib.NewHidden(said("h"))
	ask("hidden", hidden{h}, &hidden{h})
	ask("hiddenOuter", hiddenOuter{lib.Outer{Hidden: h}}, &hiddenOuter{lib.Outer{Hidden: h}})
	ask("hiddenPointer", hiddenPointer{&h}, &hiddenPointer{&h})
	ask("hiddenToPointer", hiddenToPointer{lib.ToHidden{Hidden: &h}})
	ask("overHidden", overHidden{hidden{h}}, &overHidden{hidden{h}})
	ask("overHiddenPointer", overHiddenPointer{&hidden{h}})
	ask("generic", generic[int]{h, 1}, &generic[string]{h, ""})
	fmt.Println(text{lib.NewText(said("t"))}, &text{lib.NewText(said("t"))})

	far := lib.Far{Near: lib.Near{Decoder: said("far")}}
	ask("beside", beside{far, mine{lib.V{N: 1}}}, &beside{far, mine{lib.V{N: 2}}})
	ask("besidePointer", besidePointer{far, &mine{lib.V{N: 3}}})
	ask("overBeside", overBeside{beside{far, mine{lib.V{N: 4}}}})

	ask("byPointer", byPointer{lib.ByPointer{Counter: &lib.Counter{}}}, &byPointer{lib.ByPointer{Counter: &lib.Counter{}}})
	ask("byPointer2", byPointer2{lib.ByPointer2{ByPointer: lib.ByPointer{Counter: &lib.Counter{}}}})
	ask("byValue", byValue{}, &byValue{})

	ask("shadowed", shadowed{h}, &shadowed{h})
	ask("tied", tied{h, far.Near}, &tied{h, far.Near})

	// Converted, called, and as method values and expressions.
	var d, e lib.Decoder = hidden{h}, &beside{far, mine{lib.V{N: 5}}}
	var w lib.Writer = byPointer{lib.ByPointer{Counter: &lib.Counter{}}}
	f, g := hidden{h}.Decode, hidden.Decode
	fmt.Println(d.Decode(), e.Decode(), w.Write(), w.Write(), f(), g(hidden{h}), beside.Decode(beside{far, mine{lib.V{N: 6}}}))
}
