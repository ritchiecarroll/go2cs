package main

import (
	"fmt"
	"hlf/lib"
)

type sealer interface{ seal() string }
type inner struct{ lib.A }

type half struct{ inner }

func (half) Dec() string  { return "half dec" }
func (half) seal() string { return "half" }

type quarter struct{ half }

type halfAlone struct{ inner }

func (halfAlone) Dec() string { return "alone dec" }

type halfPointer struct{ *inner }

func (*halfPointer) Dec() string  { return "pointer dec" }
func (*halfPointer) seal() string { return "half pointer" }

func show(name string, a lib.A) {
	fmt.Println(name, a.Dec(), lib.Call(a), lib.CallOnly(a), lib.Ask(a), lib.AskOnly(a), lib.Switch(a), lib.Reflect(a))
	if s, ok := a.(sealer); ok {
		fmt.Println(s.seal())
	}
}

func main() {
	v := lib.V{N: "v"}
	h := half{inner{v}}
	show("half", h)
	show("*half", &h)
	q := quarter{h}
	show("quarter", q)
	show("*quarter", &q)
	fmt.Println(h.seal(), q.seal(), sealer(q).seal())
	a := halfAlone{inner{v}}
	show("halfAlone", a)
	show("*halfAlone", &a)
	p := halfPointer{&inner{v}}
	show("*halfPointer", &p)
	fmt.Println(p.seal())
}
