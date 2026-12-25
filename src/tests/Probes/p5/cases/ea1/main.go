package main

import (
	"fmt"

	"example.com/ea1/lib"
)

type Base struct{ N int }

func (Base) Name() string { return "Base" }

type AMid = struct {
	Base
	Z int
}

type Box[T any] struct{ V T }

func (*Box[T]) Name() string { return "Box" }

type IntBox = Box[int]
type VBox[T any] struct{ V T }

func (VBox[T]) Name() string { return "VBox" }

type P struct{ N int }

func (*P) Name() string { return "P" }

type S0 struct {
	*VBox[int]
	F P
	AMid
}
type S1 struct {
	*VBox[int]
	Base
}
type S3 struct{ AMid }
type S4 struct {
	Base
	F P
}

type A struct {
	AMid
	*S0
	*IntBox
}
type B struct {
	*S0
	*IntBox
}
type C struct {
	*S1
	*IntBox
}
type D struct {
	*S3
	*IntBox
}
type E struct {
	*S4
	*IntBox
}
type F struct {
	AMid
	*S4
	*IntBox
}
type G struct {
	Base2
	*IntBox
}
type Base2 struct{ *S4 }
type H struct {
	AMid
	*S0
	*Box[int]
}

func t[T lib.Namer](n string, v T) {
	fmt.Println(n, lib.Ask(v), lib.Ask(&v), v.Name(), any(v).(lib.Namer).Name(), lib.Namer(v).Name())
}
func main() {
	b := &IntBox{}
	t("A", A{IntBox: b, S0: &S0{}})
	t("B", B{IntBox: b, S0: &S0{}})
	t("C", C{IntBox: b, S1: &S1{}})
	t("D", D{IntBox: b, S3: &S3{}})
	t("E", E{IntBox: b, S4: &S4{}})
	t("F", F{IntBox: b, S4: &S4{}})
	t("G", G{IntBox: b})
	t("H", H{Box: b, S0: &S0{}})
	x := A{IntBox: b}
	var n lib.Namer = x
	fmt.Println("var", n.Name(), x.Name())
	n = &x
	fmt.Println("ptr", n.Name(), lib.Ask(&x))
}
