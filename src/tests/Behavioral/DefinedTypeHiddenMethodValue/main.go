// A method value of a method that a type defined over another package's struct takes from an interface below a field this
// package cannot name: `f := dh.Decode` with `type DH lib.Handle`, lib's `Handle{ holder }`, `holder{ decoderI }`. In C# the
// method is an extension of DH, which makes no method group (CS1113). Go evaluates the receiver when it makes the value, so
// a later write to it is not seen.
package main

import (
	"DefinedTypeHiddenMethodValue/lib"
	"fmt"
)

type DH lib.Handle
type DD lib.Direct
type S struct{ DH }
type P struct{ *DH }
type F struct{ lib.LH }
type FP struct{ *lib.LH }
type SD struct{ DD }
type PD struct{ *DD }
type SH struct{ lib.Handle }
type PH struct{ *lib.Handle }
type DSH SH

func call(name string, f func() string, g func(int, ...int) int) {
	fmt.Println(name, f(), g(1, 2, 3))
}

func ret(s S) func() string { return s.Decode }

func main() {
	a, b := lib.NewHandle("a"), lib.NewHandle("b")
	{
		dh := DH(a)
		f, g := dh.Decode, dh.Add
		dh = DH(b)
		call("dh", f, g)
		call("dh arg", dh.Decode, dh.Add)
	}
	{
		dh := DH(a)
		p := &dh
		f := p.Decode
		*p = DH(b)
		fmt.Println("*dh", f(), p.Decode())
		call("*dh arg", p.Decode, p.Add)
	}
	{
		dd := DD(lib.NewDirect("a"))
		p := &dd
		f, h := dd.Decode, p.Decode
		dd = DD(lib.NewDirect("b"))
		fmt.Println("dd", f(), h())
		call("dd arg", dd.Decode, p.Add)
	}
	{
		s := S{DH(a)}
		p := &s
		f, h := s.Decode, p.Decode
		s.DH = DH(b)
		fmt.Println("s", f(), h(), ret(s)())
		call("s arg", s.Decode, p.Add)
	}
	{
		dh := DH(a)
		s := P{&dh}
		p := &s
		f, h := s.Decode, p.Decode
		*s.DH = DH(b)
		fmt.Println("p", f(), h())
		call("p arg", s.Decode, p.Add)
	}
	{
		s := F{lib.NewLH("a")}
		p := &s
		f, h := s.Decode, p.Decode
		s.LH = lib.NewLH("b")
		fmt.Println("f", f(), h())
		call("f arg", s.Decode, p.Add)
	}
	{
		l := lib.NewLH("a")
		s := FP{&l}
		f, h := s.Decode, l.Decode
		*s.LH = lib.NewLH("b")
		fmt.Println("fp", f(), h())
		call("fp arg", s.Decode, l.Add)
	}
	{
		dd := DD(lib.NewDirect("a"))
		s := SD{dd}
		q := PD{&dd}
		f, h := s.Decode, q.Decode
		s.DD, *q.DD = DD(lib.NewDirect("b")), DD(lib.NewDirect("c"))
		fmt.Println("sd", f(), h())
		call("sd arg", s.Decode, q.Add)
	}
	{
		s := SH{a}
		q := PH{&a}
		d := DSH(s)
		f, h, i := s.Decode, q.Decode, d.Decode
		s.Handle, *q.Handle, d.Handle = b, b, b
		fmt.Println("sh", f(), h(), i())
		call("sh arg", s.Decode, q.Add)
		call("dsh arg", d.Decode, d.Add)
	}
}
