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
	}
	{
		w := lib.NewWrapOwn()
		a, b, c, d := AWrapOwn{w}, BWrapOwn{&w}, CWrapOwn{w}, DWrapOwn{CWrapOwn{w}}
		show("WrapOwn", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
	}
	{
		w := lib.NewWrapAlias()
		a, b, c, d := AWrapAlias{w}, BWrapAlias{&w}, CWrapAlias{w}, DWrapAlias{CWrapAlias{w}}
		show("WrapAlias", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
	}
	{
		w := lib.NewWrapGen()
		a, b, c, d := AWrapGen{w}, BWrapGen{&w}, CWrapGen{w}, DWrapGen{CWrapGen{w}}
		show("WrapGen", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(w, &w, a, &a, b, &b, c, &c, d, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
	}
	{
		w := lib.NewWrapTwo()
		a, b, c, d := AWrapTwo{w}, BWrapTwo{&w}, CWrapTwo{w}, DWrapTwo{CWrapTwo{w}}
		show("WrapTwo", w, &w, a, &a, b, &b, c, &c, d, &d)
		fmt.Println(lib.Call(&w, &a, b, &b, &c, &d), lib.CallJ(w, &w, a, &a, b, &b, c, &c, d, &d))
	}
}
