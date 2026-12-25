package main

import (
	"fmt"

	"example.com/probe/lib"
)

type mine interface{ m() string }

type AWrap struct{ lib.Wrap }
type BWrap struct{ *lib.Wrap }
type CWrap struct{ lib.Wrap }

func (CWrap) m() string { return "C.m" }

type DWrap struct{ CWrap }

type AWrapOwn struct{ lib.WrapOwn }
type BWrapOwn struct{ *lib.WrapOwn }
type CWrapOwn struct{ lib.WrapOwn }

func (CWrapOwn) m() string { return "C.m" }

type DWrapOwn struct{ CWrapOwn }

type AWrapAlias struct{ lib.WrapAlias }
type BWrapAlias struct{ *lib.WrapAlias }
type CWrapAlias struct{ lib.WrapAlias }

func (CWrapAlias) m() string { return "C.m" }

type DWrapAlias struct{ CWrapAlias }

type AWrapGen struct{ lib.WrapGen[int] }
type BWrapGen struct{ *lib.WrapGen[int] }
type CWrapGen struct{ lib.WrapGen[int] }

func (CWrapGen) m() string { return "C.m" }

type DWrapGen struct{ CWrapGen }

type AWrapKept struct{ lib.WrapKept[int] }
type BWrapKept struct{ *lib.WrapKept[int] }
type CWrapKept struct{ lib.WrapKept[int] }

func (CWrapKept) m() string { return "C.m" }

type DWrapKept struct{ CWrapKept }

type ABelow struct{ lib.Below }
type BBelow struct{ *lib.Below }
type CBelow struct{ lib.Below }

func (CBelow) m() string { return "C.m" }

type DBelow struct{ CBelow }

type AWrapTwo struct{ lib.WrapTwo }
type BWrapTwo struct{ *lib.WrapTwo }
type CWrapTwo struct{ lib.WrapTwo }

func (CWrapTwo) m() string { return "C.m" }

type DWrapTwo struct{ CWrapTwo }

func show(n string, vs ...any) {
	fmt.Print(n)
	for _, v := range vs {
		mm := "-"
		if x, ok := v.(mine); ok {
			mm = x.m()
		}
		fmt.Print(" | ", lib.Is(v), ", ", mm)
	}
	fmt.Println()
}

func main() {
	{
		w := lib.NewWrap()
		a, b, c, d := AWrap{w}, BWrap{&w}, CWrap{w}, DWrap{CWrap{w}}
		show("Wrap", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
	{
		w := lib.NewWrapOwn()
		a, b, c, d := AWrapOwn{w}, BWrapOwn{&w}, CWrapOwn{w}, DWrapOwn{CWrapOwn{w}}
		show("WrapOwn", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
	{
		w := lib.NewWrapAlias()
		a, b, c, d := AWrapAlias{w}, BWrapAlias{&w}, CWrapAlias{w}, DWrapAlias{CWrapAlias{w}}
		show("WrapAlias", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
	{
		w := lib.NewWrapGen()
		a, b, c, d := AWrapGen{w}, BWrapGen{&w}, CWrapGen{w}, DWrapGen{CWrapGen{w}}
		show("WrapGen", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
	{
		w := lib.NewWrapKept()
		a, b, c, d := AWrapKept{w}, BWrapKept{&w}, CWrapKept{w}, DWrapKept{CWrapKept{w}}
		show("WrapKept", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
	{
		w := lib.NewBelow()
		a, b, c, d := ABelow{w}, BBelow{&w}, CBelow{w}, DBelow{CBelow{w}}
		show("Below", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
	{
		w := lib.NewWrapTwo()
		a, b, c, d := AWrapTwo{w}, BWrapTwo{&w}, CWrapTwo{w}, DWrapTwo{CWrapTwo{w}}
		show("WrapTwo", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(&w, &a, b, &b, &c, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
		fmt.Println(lib.F(&w), lib.F(&a), lib.F(b), lib.F(&c))
	}
}
