package main

import (
	"fmt"
	"u8b/lib"
)

type X struct{}

func (X) Decode() string { return "x" }

type L struct{ X }
type M struct{ L }
type M2 struct{ M }
type M3 struct{ M2 }
type M4 struct{ M3 }
type Sp struct {
	lib.Far
	M
}
type Sd struct {
	lib.Far
	M4
}
type Side struct {
	lib.Far
	lib.Near
}
type W struct{ lib.Near }
type W2 struct{ W }
type Side2 struct {
	lib.Far
	W
}
type XX struct{}

func (XX) Decode() string { return "xx" }

type LL struct {
	X
	XX
}
type Amb struct {
	lib.Near
	Q
}
type Q struct{ R }
type R struct{ LL }

func main() {
	s := Sp{}
	var d lib.Decoder = &s
	fmt.Println(d.Decode(), s.Decode())
	d = Sd{}
	fmt.Println(d.Decode(), Sd{}.Decode())
	d = Side{}
	fmt.Println(d.Decode(), Side{}.Decode())
	d = Side2{}
	fmt.Println(d.Decode(), Side2{}.Decode())
	d = Amb{}
	fmt.Println(d.Decode(), Amb{}.Decode())
}
