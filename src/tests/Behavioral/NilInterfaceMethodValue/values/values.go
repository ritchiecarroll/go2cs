// Package values takes method values of embedded interfaces, nil or not, and replaces the interface afterwards: Go has saved it.
package values

import (
	"fmt"

	"NilInterfaceMethodValue/lib"
)

type S struct{ lib.Speaker }
type D struct{ S }
type PD struct{ *D }
type Def S
type ODef struct{ Def }
type DH lib.Hid
type DHE struct{ DH }
type DG lib.Gen[int]
type DGE struct{ DG }
type OH struct {
	lib.Hid
	n int
}
type OT struct{ *lib.Two }
type G[T any] struct {
	S
	v []T
}
type tie interface{ Speak() string }
type Own struct{ tie }

func (o *Own) Set(s string) { o.tie = lib.Say{S: s} }

func try(name string, f func() func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, r)
		}
	}()
	g := f()
	fmt.Print(name, " bound, ")
	fmt.Println(g())
}

// Run takes them, from this package's structs and from another's with an interface it does not export.
func Run() {
	a := lib.Say{S: "a"}
	try("Pub", func() func() string { return lib.Pub{}.Speak })
	try("Pub a", func() func() string { p := lib.Pub{Speaker: a}; f := p.Speak; p.Speaker = nil; return f })
	try("Hid", func() func() string { return lib.Hid{}.Speak })
	try("Hid a", func() func() string { h := lib.NewHid("a"); f := h.Speak; h.Set("b"); return f })
	try("*Hid", func() func() string { return (&lib.Hid{}).Speak })
	try("*Hid nil", func() func() string { var h *lib.Hid; return h.Speak })
	try("*Hid a", func() func() string { h := lib.NewHid("a"); p := &h; f := p.Speak; h.Set("b"); return f })
	try("Deep", func() func() string { var d lib.Deep; return d.Speak })
	try("Deep a", func() func() string { d := lib.Deep{Hid: lib.NewHid("a")}; f := d.Speak; d.Set("b"); return f })
	try("*Deep", func() func() string { d := &lib.Deep{}; return d.Speak })
	try("Two", func() func() string { return lib.Two{}.Speak })
	try("Two a", func() func() string { t := lib.NewTwo("a"); f := t.Speak; t.Set("b"); return f })
	try("PTwo", func() func() string { return lib.PTwo{}.Speak })
	try("PTwo half", func() func() string { return lib.Half().Speak })
	try("Wrapper", func() func() string { return lib.Wrapper{}.Speak })
	try("Wrapper a", func() func() string { w := lib.NewWrapper("a"); f := w.Speak; w.Speaker = nil; return f })
	try("*Wrapper", func() func() string { w := &lib.Wrapper{}; return w.Speak })
	try("Gen", func() func() string { return lib.Gen[string]{}.Speak })
	try("Gen a", func() func() string { g := lib.NewGen("a"); f := g.Speak; g.Set("b"); return f })
	try("S", func() func() string { return S{}.Speak })
	try("S a", func() func() string { s := S{a}; f := s.Speak; s.Speaker = lib.Say{S: "b"}; return f })
	try("D", func() func() string { var d D; return d.Speak })
	try("D a", func() func() string { d := D{S{a}}; f := d.Speak; d.Speaker = nil; return f })
	try("PD", func() func() string { return PD{&D{}}.Speak })
	try("PD nil", func() func() string { return PD{}.Speak })
	try("Def", func() func() string { return Def{}.Speak })
	try("Def a", func() func() string { d := Def{a}; f := d.Speak; d.Speaker = nil; return f })
	try("ODef", func() func() string { return ODef{}.Speak })
	try("ODef a", func() func() string { return ODef{Def{a}}.Speak })
	try("OH", func() func() string { return OH{}.Speak })
	try("OH a", func() func() string { o := OH{Hid: lib.NewHid("a")}; f := o.Speak; o.Set("b"); return f })
	try("OT", func() func() string { t := lib.Two{}; return OT{&t}.Speak })
	try("OT nil", func() func() string { return OT{}.Speak })
	try("OT a", func() func() string { t := lib.NewTwo("a"); f := OT{&t}.Speak; t.Set("b"); return f })
	try("G", func() func() string { return G[int]{}.Speak })
	try("G a", func() func() string { g := G[int]{S: S{a}}; f := g.Speak; g.Speaker = nil; return f })
	try("Own", func() func() string { return Own{}.Speak })
	try("Own a", func() func() string { o := Own{a}; f := o.Speak; o.Set("b"); return f })
	h := lib.NewHid("w")
	f := h.With
	h.Set("z")
	fmt.Println(f(1, "x", "y"), h.With(2))
	func() {
		defer func() { fmt.Println(recover() != nil) }()
		k := lib.Hid{}.With
		_ = k
		fmt.Println("no")
	}()
	fs := []func() string{h.Speak, D{S{a}}.Speak, lib.NewTwo("t").Speak}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
