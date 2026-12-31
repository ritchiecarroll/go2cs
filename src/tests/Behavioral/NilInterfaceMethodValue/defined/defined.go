// Package defined does the same through types defined over another package's structs, which did not build (CS1113).
package defined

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

type DH2 DH
type PDH struct{ *DH }
type AH = DH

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

// Run takes them.
func Run() {
	try("DH", func() func() string { return DH{}.Speak })
	try("DH a", func() func() string { d := DH(lib.NewHid("a")); return d.Speak })
	try("DHE", func() func() string { return DHE{}.Speak })
	try("DGE a", func() func() string { return DGE{DG(lib.NewGen("a"))}.Speak })
	try("DGE", func() func() string { return DGE{}.Speak })
	try("DH2 a", func() func() string { return DH2(lib.NewHid("a")).Speak })
	try("DH2", func() func() string { return DH2{}.Speak })
	try("PDH", func() func() string { return PDH{&DH{}}.Speak })
	try("PDH nil", func() func() string { return PDH{}.Speak })
	try("PDH a", func() func() string { d := DH(lib.NewHid("a")); return PDH{&d}.Speak })
	try("*DH", func() func() string { return (&DH{}).Speak })
	try("*DH a", func() func() string { d := DH(lib.NewHid("a")); p := &d; f := p.Speak; d = DH{}; return f })
	try("AH a", func() func() string { return AH(lib.NewHid("a")).Speak })
	try("DHE a", func() func() string { d := DHE{DH(lib.NewHid("a"))}; f := d.Speak; d = DHE{}; return f })
	try("DG a", func() func() string { return DG(lib.NewGen("a")).Speak })
	w := DH(lib.NewHid("w")).With
	fmt.Println(w(1, "a", "b"))
}
